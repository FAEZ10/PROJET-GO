package main

import (
	"battleship/game"
	"battleship/server"
	"battleship/ui"
	"bufio"
	"flag"
	"fmt"
	"math/rand"
	"net"
	"os"
	"os/signal"
	"strings"
	"syscall"
	"time"
)


func printBanner() {
	fmt.Println("BATAILLE NAVALE")
	fmt.Println()
	fmt.Println("Fonctionnalites:")
	fmt.Println("  - Jeu en temps reel - Multijoueur")
	fmt.Println("  - Plusieurs types de tirs")
	fmt.Println("  - Evenements aleatoires")
	fmt.Println("  - Messages entre joueurs")
	fmt.Println()
}

func getLocalIP() string {
	addrs, err := net.InterfaceAddrs()
	if err != nil {
		return "localhost"
	}
	for _, addr := range addrs {
		if ipnet, ok := addr.(*net.IPNet); ok && !ipnet.IP.IsLoopback() {
			if ipnet.IP.To4() != nil {
				return ipnet.IP.String()
			}
		}
	}
	return "localhost"
}

func main() {
	rand.Seed(time.Now().UnixNano())

	port := flag.Int("port", 8080, "Port du serveur")
	name := flag.String("name", "", "Nom du joueur")
	boardSize := flag.Int("size", 10, "Taille du plateau (10-20)")
	moveBoats := flag.Bool("move", false, "Activer le deplacement des bateaux")
	rounds := flag.Int("rounds", 1, "Nombre de manches")
	flag.Parse()

	opponents := flag.Args()

	printBanner()

	if *name == "" {
		fmt.Print("Entrez votre nom de joueur: ")
		reader := bufio.NewReader(os.Stdin)
		input, _ := reader.ReadString('\n')
		*name = strings.TrimSpace(input)
		if *name == "" {
			*name = fmt.Sprintf("Amiral_%d", rand.Intn(1000))
		}
	}

	if *boardSize < 10 {
		*boardSize = 10
	} else if *boardSize > 20 {
		*boardSize = 20
	}

	localIP := getLocalIP()
	address := fmt.Sprintf("%s:%d", localIP, *port)

	fmt.Printf("\nConfiguration:\n")
	fmt.Printf("   Joueur: %s\n", *name)
	fmt.Printf("   Adresse: %s\n", address)
	fmt.Printf("   Taille: %dx%d\n", *boardSize, *boardSize)
	fmt.Printf("   Deplacement: %v\n", *moveBoats)
	fmt.Printf("   Manches: %d\n", *rounds)

	gameState := game.NewGameState(*name, address, *boardSize)
	gameState.SetMaxRounds(*rounds)

	srv := server.NewServer(gameState, *port, *moveBoats)

	go func() {
		if err := srv.Start(); err != nil {
			if !strings.Contains(err.Error(), "Server closed") {
				fmt.Printf("Erreur serveur: %v\n", err)
				os.Exit(1)
			}
		}
	}()

	time.Sleep(500 * time.Millisecond)

	fmt.Printf("\nServeur demarre !\n")
	fmt.Printf("   Les autres joueurs peuvent vous attaquer a: %s\n", address)

	fmt.Printf("\nVos bateaux ont ete places:\n")
	boats := gameState.Board.GetBoatsList()
	for _, boat := range boats {
		fmt.Printf("   %s (taille: %d)\n", boat["name"], boat["size"])
	}

	sigChan := make(chan os.Signal, 1)
	signal.Notify(sigChan, syscall.SIGINT, syscall.SIGTERM)

	go func() {
		<-sigChan
		fmt.Println("\nArret du jeu...")
		srv.Stop()
		os.Exit(0)
	}()

	if len(opponents) == 0 {
		fmt.Printf("\nAjouter des adversaires\n")
		fmt.Println("   Entrez les adresses (format: ip:port)")
		fmt.Println("   Tapez 'ok' pour terminer, ou Entree pour jouer seul.")
		fmt.Println()

		reader := bufio.NewReader(os.Stdin)
		for {
			fmt.Print("   Adversaire> ")
			input, _ := reader.ReadString('\n')
			input = strings.TrimSpace(input)

			if input == "" || strings.ToLower(input) == "ok" {
				break
			}

			if strings.Contains(input, ":") {
				parts := strings.Split(input, ":")
				if len(parts) == 2 && len(parts[1]) > 0 {
					opponents = append(opponents, input)
					fmt.Printf("   Adversaire ajoute: %s\n", input)
				} else {
					fmt.Printf("   Format invalide. Utilisez: ip:port (ex: localhost:8081)\n")
				}
			} else {
				fmt.Printf("   Format invalide. Utilisez: ip:port (ex: localhost:8081)\n")
			}
		}
	}

	fmt.Printf("\nLancement du jeu...\n")
	time.Sleep(1 * time.Second)

	tui := ui.NewTUI(gameState)
	tui.RunWithArgs(opponents)

	srv.Stop()
}

