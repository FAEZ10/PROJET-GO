package ui

import (
	"battleship/client"
	"battleship/game"
	"bufio"
	"fmt"
	"os"
	"os/exec"
	"runtime"
	"sort"
	"strconv"
	"strings"
	"sync"
	"time"
)

type TUI struct {
	gameState       *game.GameState
	client          *client.Client
	currentTarget   string
	running         bool
	mu              sync.RWMutex
	lastMessages    []string
	specialShots    int
	notifications   []string
	notifMu         sync.Mutex
}

func NewTUI(gameState *game.GameState) *TUI {
	return &TUI{
		gameState:     gameState,
		client:        client.NewClient(),
		running:       true,
		lastMessages:  make([]string, 0),
		specialShots:  3,
		notifications: make([]string, 0),
	}
}

func ClearScreen() {
	var cmd *exec.Cmd
	if runtime.GOOS == "windows" {
		cmd = exec.Command("cmd", "/c", "cls")
	} else {
		cmd = exec.Command("clear")
	}
	cmd.Stdout = os.Stdout
	cmd.Run()
}

func (t *TUI) AddNotification(msg string) {
	t.notifMu.Lock()
	defer t.notifMu.Unlock()
	
	t.notifications = append(t.notifications, msg)
	if len(t.notifications) > 5 {
		t.notifications = t.notifications[len(t.notifications)-5:]
	}
}

func GetCellChar(state game.CellState, isOwn bool) string {
	switch state {
	case game.Empty:
		return "."
	case game.Water:
		return "O"
	case game.Hit:
		return "X"
	case game.Ship:
		if isOwn {
			return "B"
		}
		return "."
	case game.Sunk:
		return "S"
	case game.Paralyzed:
		return "*"
	default:
		return "?"
	}
}

func (t *TUI) RenderBoard(grid [][]game.CellState, title string, isOwn bool) string {
	var sb strings.Builder
	size := len(grid)

	sb.WriteString(title + "\n")
	sb.WriteString("   ")
	for i := 0; i < size; i++ {
		sb.WriteString(fmt.Sprintf(" %c ", 'A'+i))
	}
	sb.WriteString("\n")
	
	for y := 0; y < size; y++ {
		sb.WriteString(fmt.Sprintf("%2d ", y+1))
		for x := 0; x < size; x++ {
			sb.WriteString(" " + GetCellChar(grid[y][x], isOwn) + " ")
		}
		sb.WriteString("\n")
	}
	
	return sb.String()
}

func (t *TUI) RenderStatus() string {
	var sb strings.Builder
	
	t.mu.RLock()
	defer t.mu.RUnlock()
	
	profile := t.gameState.Profile
	sb.WriteString(fmt.Sprintf("\nBATAILLE NAVALE - %s\n", profile.Name))
	sb.WriteString("--------------------------------\n")
	
	boatsAlive := t.gameState.Board.GetBoatsAlive()
	totalBoats := len(game.StandardBoats())
	
	if boatsAlive == 0 {
		sb.WriteString("DEFAITE - Tous vos bateaux ont ete coules !\n")
	} else {
		sb.WriteString(fmt.Sprintf("Bateaux restants: %d/%d\n", boatsAlive, totalBoats))
		sb.WriteString(fmt.Sprintf("Tirs speciaux: %d disponibles\n", t.specialShots))
	}
	
	sb.WriteString(fmt.Sprintf("\nAdversaires (%d):\n", len(t.gameState.Opponents)))
	
	addresses := make([]string, 0, len(t.gameState.Opponents))
	for addr := range t.gameState.Opponents {
		addresses = append(addresses, addr)
	}
	sort.Strings(addresses)
	
	for i, addr := range addresses {
		opp := t.gameState.Opponents[addr]
		status := "EN VIE"
		if !opp.IsAlive {
			status = "VAINCU"
		}
		
		marker := "  "
		if addr == t.currentTarget {
			marker = "-> "
		}
		
		sb.WriteString(fmt.Sprintf("%s[%d] %s - %s (Bateaux: %d) [%s]\n", 
			marker, i+1, addr, opp.Profile.Name, opp.BoatsAlive, status))
	}
	
	if len(t.gameState.Opponents) == 0 {
		sb.WriteString("  Aucun adversaire connecte\n")
	}
	
	return sb.String()
}

func (t *TUI) RenderHelp() string {
	var sb strings.Builder
	
	sb.WriteString("\nCOMMANDES:\n")
	sb.WriteString("  tir <coord>       - Tir normal (ex: tir A5)\n")
	sb.WriteString("  tir <coord> croix - Tir en croix\n")
	sb.WriteString("  tir <coord> para  - Tir paralysant\n")
	sb.WriteString("  cibler <n>        - Selectionner l'adversaire n\n")
	sb.WriteString("  ajouter <addr>    - Ajouter un adversaire\n")
	sb.WriteString("  msg <texte>       - Envoyer un message\n")
	sb.WriteString("  actualiser        - Rafraichir l'affichage\n")
	sb.WriteString("  quit              - Quitter\n")
	
	return sb.String()
}

func (t *TUI) RenderNotifications() string {
	t.notifMu.Lock()
	defer t.notifMu.Unlock()
	
	if len(t.notifications) == 0 {
		return ""
	}
	
	var sb strings.Builder
	sb.WriteString("\nNOTIFICATIONS:\n")
	for _, notif := range t.notifications {
		sb.WriteString(fmt.Sprintf("  - %s\n", notif))
	}
	
	return sb.String()
}

func (t *TUI) RenderMessages() string {
	if len(t.lastMessages) == 0 {
		return ""
	}
	
	var sb strings.Builder
	sb.WriteString("\nMESSAGES:\n")
	for _, msg := range t.lastMessages {
		sb.WriteString(fmt.Sprintf("  %s\n", msg))
	}
	
	return sb.String()
}

func (t *TUI) RefreshDisplay() {
	ClearScreen()
	
	fmt.Print(t.RenderStatus())
	
	fmt.Println()
	fmt.Print(t.RenderBoard(t.gameState.Board.GetFullBoardState(), "VOTRE ZONE NAVALE", true))
	
	if t.currentTarget != "" {
		t.mu.RLock()
		opp, exists := t.gameState.Opponents[t.currentTarget]
		t.mu.RUnlock()
		
		if exists && len(opp.KnownBoard) > 0 {
			fmt.Println()
			title := fmt.Sprintf("CIBLE: %s (%s)", opp.Profile.Name, t.currentTarget)
			fmt.Print(t.RenderBoard(opp.KnownBoard, title, false))
		}
	}
	
	fmt.Print(t.RenderNotifications())
	fmt.Print(t.RenderMessages())
	fmt.Print(t.RenderHelp())
	
	fmt.Printf("\n> ")
}

func (t *TUI) ProcessCommand(input string) {
	input = strings.TrimSpace(input)
	if input == "" {
		return
	}
	
	parts := strings.Fields(input)
	command := strings.ToLower(parts[0])
	
	switch command {
	case "tir", "fire", "f", "t":
		t.handleFire(parts[1:])
	
	case "cibler", "target", "c":
		t.handleTarget(parts[1:])
	
	case "ajouter", "add", "a":
		t.handleAdd(parts[1:])
	
	case "msg", "message", "m":
		t.handleMessage(parts[1:])
	
	case "actualiser", "refresh", "r":
		t.updateOpponents()
		t.AddNotification("Affichage actualise")
	
	case "aide", "help", "h", "?":
	
	case "quit", "quitter", "exit", "q":
		t.running = false
		fmt.Println("A bientot !")
		return
	
	default:
		if len(parts[0]) >= 2 {
			x, y, err := client.ParseCoordinates(parts[0])
			if err == nil {
				hitType := "normal"
				if len(parts) > 1 {
					hitType = strings.ToLower(parts[1])
				}
				t.executeHit(x, y, hitType)
				return
			}
		}
		t.AddNotification(fmt.Sprintf("Commande inconnue: %s", command))
	}
}

func (t *TUI) handleFire(args []string) {
	if len(args) < 1 {
		t.AddNotification("Usage: tir <coord> [type]")
		return
	}
	
	x, y, err := client.ParseCoordinates(args[0])
	if err != nil {
		t.AddNotification(err.Error())
		return
	}
	
	hitType := "normal"
	if len(args) > 1 {
		switch strings.ToLower(args[1]) {
		case "croix", "cross", "+":
			hitType = "cross"
		case "para", "paralyse", "paralysant", "p":
			hitType = "paralyze"
		}
	}
	
	t.executeHit(x, y, hitType)
}

func (t *TUI) executeHit(x, y int, hitType string) {
	if t.currentTarget == "" {
		t.AddNotification("Aucune cible selectionnee ! Utilisez 'cibler <n>'")
		return
	}
	
	if !t.gameState.IsAlive {
		t.AddNotification("Vous etes elimine ! Vous ne pouvez plus tirer.")
		return
	}
	
	if hitType != "normal" && hitType != "" {
		if t.specialShots <= 0 {
			t.AddNotification("Plus de tirs speciaux disponibles !")
			return
		}
		t.specialShots--
	}
	
	coord := client.FormatCoordinates(x, y)
	t.AddNotification(fmt.Sprintf("Tir sur %s en %s (%s)...", t.currentTarget, coord, hitType))
	
	result, err := t.client.Hit(t.currentTarget, x, y, hitType, t.gameState.Profile.Name)
	if err != nil {
		t.AddNotification("Erreur: " + err.Error())
		return
	}
	
	for _, hit := range result.Results {
		t.gameState.UpdateOpponentBoard(t.currentTarget, hit.X, hit.Y, hit.Result)
	}
	
	t.AddNotification(result.Message)
	
	if result.GameOver {
		t.gameState.UpdateOpponentBoats(t.currentTarget, 0)
		t.AddNotification("Victoire ! " + t.currentTarget + " est vaincu !")
	} else {
		boats, err := t.client.GetBoats(t.currentTarget)
		if err == nil {
			t.gameState.UpdateOpponentBoats(t.currentTarget, boats.Count)
		}
	}
}

func (t *TUI) handleTarget(args []string) {
	if len(args) < 1 {
		t.AddNotification("Usage: cibler <numero>")
		return
	}
	
	n, err := strconv.Atoi(args[0])
	if err != nil || n < 1 {
		t.AddNotification("Numero invalide")
		return
	}
	
	t.mu.RLock()
	addresses := make([]string, 0, len(t.gameState.Opponents))
	for addr := range t.gameState.Opponents {
		addresses = append(addresses, addr)
	}
	sort.Strings(addresses)
	t.mu.RUnlock()
	
	if n > len(addresses) {
		t.AddNotification("Adversaire inexistant")
		return
	}
	
	t.currentTarget = addresses[n-1]
	t.AddNotification(fmt.Sprintf("Cible selectionnee: %s", t.currentTarget))
	
	t.updateOpponentBoard(t.currentTarget)
}

func (t *TUI) handleAdd(args []string) {
	if len(args) < 1 {
		t.AddNotification("Usage: ajouter <adresse:port>")
		return
	}
	
	address := args[0]
	t.AddNotification(fmt.Sprintf("Connexion a %s...", address))
	
	if !t.client.Ping(address) {
		t.AddNotification("Impossible de se connecter a " + address)
		return
	}
	
	profile, err := t.client.GetProfile(address)
	if err != nil {
		t.gameState.AddOpponent(address, nil)
	} else {
		t.gameState.AddOpponent(address, profile.Profile)
	}
	
	t.AddNotification("Adversaire ajoute: " + address)
	
	if t.currentTarget == "" {
		t.currentTarget = address
	}
	
	t.updateOpponentBoard(address)
}

func (t *TUI) handleMessage(args []string) {
	if t.currentTarget == "" {
		t.AddNotification("Aucune cible selectionnee !")
		return
	}
	
	if len(args) < 1 {
		t.AddNotification("Usage: msg <message>")
		return
	}
	
	content := strings.Join(args, " ")
	err := t.client.SendMessage(t.currentTarget, t.gameState.Profile.Name, content, "chat")
	if err != nil {
		t.AddNotification("Erreur d'envoi: " + err.Error())
		return
	}
	
	t.lastMessages = append(t.lastMessages, fmt.Sprintf("[Vous -> %s] %s", t.currentTarget, content))
	if len(t.lastMessages) > 5 {
		t.lastMessages = t.lastMessages[len(t.lastMessages)-5:]
	}
}

func (t *TUI) updateOpponentBoard(address string) {
	board, err := t.client.GetBoard(address)
	if err != nil {
		return
	}
	
	t.mu.Lock()
	if opp, ok := t.gameState.Opponents[address]; ok {
		opp.KnownBoard = board.Grid
	}
	t.mu.Unlock()
}

func (t *TUI) updateOpponents() {
	t.mu.RLock()
	addresses := make([]string, 0, len(t.gameState.Opponents))
	for addr := range t.gameState.Opponents {
		addresses = append(addresses, addr)
	}
	t.mu.RUnlock()
	
	for _, addr := range addresses {
		t.updateOpponentBoard(addr)
		
		boats, err := t.client.GetBoats(addr)
		if err == nil {
			t.gameState.UpdateOpponentBoats(addr, boats.Count)
		}
	}
	
	t.updateMessages()
}

func (t *TUI) updateMessages() {
	t.mu.RLock()
	addresses := make([]string, 0, len(t.gameState.Opponents))
	for addr := range t.gameState.Opponents {
		addresses = append(addresses, addr)
	}
	t.mu.RUnlock()
	
	for _, addr := range addresses {
		messages, err := t.client.GetMessages(addr)
		if err == nil {
			for _, msg := range messages {
				if msg.To == t.gameState.Profile.Name {
					displayMsg := fmt.Sprintf("[%s -> Vous] %s", msg.From, msg.Content)
					alreadyExists := false
					for _, existing := range t.lastMessages {
						if existing == displayMsg {
							alreadyExists = true
							break
						}
					}
					if !alreadyExists {
						t.lastMessages = append(t.lastMessages, displayMsg)
						if len(t.lastMessages) > 5 {
							t.lastMessages = t.lastMessages[len(t.lastMessages)-5:]
						}
					}
				}
			}
		}
	}
}

func (t *TUI) StartBackgroundUpdates() {
	go func() {
		ticker := time.NewTicker(5 * time.Second)
		defer ticker.Stop()
		
		for range ticker.C {
			if !t.running {
				return
			}
			t.updateOpponents()
		}
	}()
}

func (t *TUI) Run() {
	t.StartBackgroundUpdates()
	
	reader := bufio.NewReader(os.Stdin)
	
	for t.running {
		t.RefreshDisplay()
		
		input, err := reader.ReadString('\n')
		if err != nil {
			break
		}
		
		t.ProcessCommand(input)
		
		if gameOver, result := t.gameState.CheckGameEnd(); gameOver {
			if result == "victory" {
				fmt.Println("\nVICTOIRE ! Vous avez vaincu tous vos adversaires !")
			} else {
				fmt.Println("\nDEFAITE ! Tous vos bateaux ont ete coules...")
			}
			
			fmt.Println("\nAppuyez sur Entree pour quitter...")
			reader.ReadString('\n')
			t.running = false
		}
	}
}

func (t *TUI) RunWithArgs(opponents []string) {
	for _, addr := range opponents {
		if addr == "" {
			continue
		}
		t.AddNotification(fmt.Sprintf("Connexion a %s...", addr))
		
		if t.client.Ping(addr) {
			profile, err := t.client.GetProfile(addr)
			if err != nil {
				t.gameState.AddOpponent(addr, nil)
			} else {
				t.gameState.AddOpponent(addr, profile.Profile)
			}
			t.AddNotification("Connecte a " + addr)
			
			if t.currentTarget == "" {
				t.currentTarget = addr
			}
		} else {
			t.AddNotification("Impossible de connecter: " + addr)
		}
	}
	
	t.Run()
}
