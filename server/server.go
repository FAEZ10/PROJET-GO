package server

import (
	"battleship/game"
	"encoding/json"
	"fmt"
	"log"
	"net/http"
	"strconv"
	"sync"
	"time"
)

type Server struct {
	GameState  *game.GameState
	port       int
	httpServer *http.Server
	mu         sync.RWMutex
	moveBoats  bool
	eventTimer *time.Ticker
}

type HitRequest struct {
	X        int    `json:"x"`
	Y        int    `json:"y"`
	Type     string `json:"type,omitempty"`
	Attacker string `json:"attacker,omitempty"`
}

type HitResponse struct {
	Results  []game.HitResult `json:"results"`
	Message  string           `json:"message"`
	ShipSunk bool             `json:"ship_sunk"`
	ShipName string           `json:"ship_name,omitempty"`
	GameOver bool             `json:"game_over"`
}

type BoardResponse struct {
	Size int               `json:"size"`
	Grid [][]game.CellState `json:"grid"`
}

type BoatsResponse struct {
	Count    int                      `json:"count"`
	Total    int                      `json:"total"`
	Boats    []map[string]interface{} `json:"boats"`
	GameOver bool                     `json:"game_over"`
}

type ProfileResponse struct {
	Profile *game.PlayerProfile `json:"profile"`
}

type MessageRequest struct {
	From    string `json:"from"`
	Content string `json:"content"`
	Type    string `json:"type"`
}

func NewServer(gameState *game.GameState, port int, moveBoats bool) *Server {
	return &Server{
		GameState: gameState,
		port:      port,
		moveBoats: moveBoats,
	}
}

func (s *Server) Start() error {
	mux := http.NewServeMux()

	mux.HandleFunc("/board", s.corsMiddleware(s.handleBoard))
	mux.HandleFunc("/boats", s.corsMiddleware(s.handleBoats))
	mux.HandleFunc("/hit", s.corsMiddleware(s.handleHit))
	mux.HandleFunc("/hits", s.corsMiddleware(s.handleHits))

	mux.HandleFunc("/profile", s.corsMiddleware(s.handleProfile))
	mux.HandleFunc("/message", s.corsMiddleware(s.handleMessage))
	mux.HandleFunc("/messages", s.corsMiddleware(s.handleMessages))
	mux.HandleFunc("/status", s.corsMiddleware(s.handleStatus))

	s.httpServer = &http.Server{
		Addr:         fmt.Sprintf(":%d", s.port),
		Handler:      mux,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
	}

	s.startEventTimer()

	log.Printf("Serveur demarre sur le port %d", s.port)
	return s.httpServer.ListenAndServe()
}

func (s *Server) Stop() error {
	if s.eventTimer != nil {
		s.eventTimer.Stop()
	}
	if s.httpServer != nil {
		return s.httpServer.Close()
	}
	return nil
}

func (s *Server) corsMiddleware(handler http.HandlerFunc) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Access-Control-Allow-Origin", "*")
		w.Header().Set("Access-Control-Allow-Methods", "GET, POST, OPTIONS")
		w.Header().Set("Access-Control-Allow-Headers", "Content-Type")
		w.Header().Set("Content-Type", "application/json")

		if r.Method == "OPTIONS" {
			w.WriteHeader(http.StatusOK)
			return
		}

		handler(w, r)
	}
}

func (s *Server) handleBoard(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	response := BoardResponse{
		Size: s.GameState.Board.Size,
		Grid: s.GameState.Board.GetBoardState(),
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleBoats(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	boatsAlive := s.GameState.Board.GetBoatsAlive()
	response := BoatsResponse{
		Count:    boatsAlive,
		Total:    len(game.StandardBoats()),
		Boats:    s.GameState.Board.GetBoatsList(),
		GameOver: boatsAlive == 0,
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleHit(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req HitRequest

	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		xStr := r.URL.Query().Get("x")
		yStr := r.URL.Query().Get("y")

		var parseErr error
		req.X, parseErr = strconv.Atoi(xStr)
		if parseErr != nil {
			http.Error(w, `{"error": "Invalid x coordinate"}`, http.StatusBadRequest)
			return
		}
		req.Y, parseErr = strconv.Atoi(yStr)
		if parseErr != nil {
			http.Error(w, `{"error": "Invalid y coordinate"}`, http.StatusBadRequest)
			return
		}
		req.Type = r.URL.Query().Get("type")
		req.Attacker = r.URL.Query().Get("attacker")
	}

	if req.X < 0 || req.X >= s.GameState.Board.Size || req.Y < 0 || req.Y >= s.GameState.Board.Size {
		http.Error(w, `{"error": "Coordinates out of bounds"}`, http.StatusBadRequest)
		return
	}

	s.mu.Lock()

	var results []game.HitResult
	if req.Type != "" && req.Type != "normal" {
		results = s.GameState.Board.SpecialHit(req.X, req.Y, req.Type, req.Attacker)
	} else {
		result := s.GameState.Board.Hit(req.X, req.Y, req.Attacker)
		results = []game.HitResult{result}
	}

	if s.moveBoats && len(results) > 0 {
		s.GameState.Board.MoveBoats()
	}

	s.mu.Unlock()

	response := HitResponse{
		Results:  results,
		GameOver: s.GameState.Board.IsGameOver(),
	}

	for _, result := range results {
		if result.ShipSunk {
			response.ShipSunk = true
			response.ShipName = result.ShipName
			response.Message = fmt.Sprintf("Coule ! Le %s a ete detruit !", result.ShipName)
		} else if result.Result == game.Hit {
			if response.Message == "" {
				response.Message = "Touche !"
			}
		} else if result.Result == game.Water {
			if response.Message == "" {
				response.Message = "Dans l'eau !"
			}
		} else if result.Result == game.Paralyzed {
			response.Message = "Zone paralysee ! Tir inefficace."
		}
	}

	if response.GameOver {
		response.Message = "Victoire ! Tous les bateaux ont ete coules !"
		s.GameState.IsAlive = false
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleHits(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	json.NewEncoder(w).Encode(s.GameState.Board.GetHitsLog())
}

func (s *Server) handleProfile(w http.ResponseWriter, r *http.Request) {
	s.mu.RLock()
	defer s.mu.RUnlock()

	response := ProfileResponse{
		Profile: s.GameState.Profile,
	}

	json.NewEncoder(w).Encode(response)
}

func (s *Server) handleMessage(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	var req MessageRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		http.Error(w, `{"error": "Invalid request"}`, http.StatusBadRequest)
		return
	}

	msg := game.Message{
		From:    req.From,
		To:      s.GameState.Profile.Name,
		Content: req.Content,
		Type:    req.Type,
	}

	s.GameState.AddMessage(msg)

	json.NewEncoder(w).Encode(map[string]string{"status": "ok"})
}

func (s *Server) handleMessages(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

	recentMessages := s.GameState.Messages
	if len(recentMessages) > 10 {
		recentMessages = recentMessages[len(recentMessages)-10:]
	}

	json.NewEncoder(w).Encode(map[string]interface{}{
		"messages": recentMessages,
	})
}

func (s *Server) handleStatus(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		http.Error(w, `{"error": "Method not allowed"}`, http.StatusMethodNotAllowed)
		return
	}

	s.mu.RLock()
	defer s.mu.RUnlock()

		status := map[string]interface{}{
		"alive":       s.GameState.IsAlive,
		"boats_alive": s.GameState.Board.GetBoatsAlive(),
		"boats_total": len(game.StandardBoats()),
		"board_size":  s.GameState.Board.Size,
	}

	json.NewEncoder(w).Encode(status)
}

func (s *Server) startEventTimer() {
	s.eventTimer = time.NewTicker(45 * time.Second)

	go func() {
		for range s.eventTimer.C {
			if !s.GameState.IsAlive {
				continue
			}

			s.mu.Lock()
			event := s.GameState.Board.TriggerRandomEvent()
			if event != nil && event.Type == "tornado" {
				s.GameState.Board.MoveBoats()
			}
			s.mu.Unlock()
		}
	}()
}

func (s *Server) GetPort() int {
	return s.port
}

