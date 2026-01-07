package game

import (
	"sync"
	"time"
)

type PlayerProfile struct {
	Name     string    `json:"name"`
	Address  string    `json:"address"`
	JoinedAt time.Time `json:"joined_at"`
}

type Message struct {
	From      string    `json:"from"`
	To        string    `json:"to"`
	Content   string    `json:"content"`
	Timestamp time.Time `json:"timestamp"`
	Type      string    `json:"type"`
}

type GameState struct {
	Board       *Board
	Profile     *PlayerProfile
	Opponents   map[string]*OpponentState
	Messages    []Message
	Round       int
	MaxRounds   int
	IsAlive     bool
	mu          sync.RWMutex
}

type OpponentState struct {
	Profile    *PlayerProfile
	KnownBoard [][]CellState
	BoatsAlive int
	LastSeen   time.Time
	IsAlive    bool
}

func NewGameState(playerName, address string, boardSize int) *GameState {
	board := NewBoard(boardSize)
	board.PlaceBoatsRandomly()

	profile := &PlayerProfile{
		Name:     playerName,
		Address:  address,
		JoinedAt: time.Now(),
	}

	return &GameState{
		Board:     board,
		Profile:   profile,
		Opponents: make(map[string]*OpponentState),
		Messages:  make([]Message, 0),
		Round:     1,
		MaxRounds: 1,
		IsAlive:   true,
	}
}

func (gs *GameState) AddOpponent(address string, profile *PlayerProfile) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if profile == nil {
		profile = &PlayerProfile{
			Name:    "Joueur @ " + address,
			Address: address,
		}
	}

	gs.Opponents[address] = &OpponentState{
		Profile:    profile,
		KnownBoard: make([][]CellState, gs.Board.Size),
		BoatsAlive: len(StandardBoats()),
		LastSeen:   time.Now(),
		IsAlive:    true,
	}

	for i := range gs.Opponents[address].KnownBoard {
		gs.Opponents[address].KnownBoard[i] = make([]CellState, gs.Board.Size)
	}
}

func (gs *GameState) UpdateOpponentBoard(address string, x, y int, result CellState) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if opp, ok := gs.Opponents[address]; ok {
		if y >= 0 && y < len(opp.KnownBoard) && x >= 0 && x < len(opp.KnownBoard[0]) {
			opp.KnownBoard[y][x] = result
		}
		opp.LastSeen = time.Now()
	}
}

func (gs *GameState) UpdateOpponentBoats(address string, count int) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if opp, ok := gs.Opponents[address]; ok {
		opp.BoatsAlive = count
		if count == 0 {
			opp.IsAlive = false
		}
		opp.LastSeen = time.Now()
	}
}

func (gs *GameState) AddMessage(msg Message) {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	msg.Timestamp = time.Now()
	gs.Messages = append(gs.Messages, msg)

	if len(gs.Messages) > 100 {
		gs.Messages = gs.Messages[len(gs.Messages)-100:]
	}
}


func (gs *GameState) CheckGameEnd() (bool, string) {
	gs.mu.RLock()
	defer gs.mu.RUnlock()

	if gs.Board.IsGameOver() {
		gs.IsAlive = false
		return true, "defeat"
	}

	aliveOpponents := 0
	for _, opp := range gs.Opponents {
		if opp.IsAlive {
			aliveOpponents++
		}
	}

	if aliveOpponents == 0 && len(gs.Opponents) > 0 {
		return true, "victory"
	}

	return false, ""
}

func (gs *GameState) NextRound() bool {
	gs.mu.Lock()
	defer gs.mu.Unlock()

	if gs.Round >= gs.MaxRounds {
		return false
	}

	gs.Round++

	gs.Board = NewBoard(gs.Board.Size)
	gs.Board.PlaceBoatsRandomly()

	for _, opp := range gs.Opponents {
		opp.KnownBoard = make([][]CellState, gs.Board.Size)
		for i := range opp.KnownBoard {
			opp.KnownBoard[i] = make([]CellState, gs.Board.Size)
		}
		opp.IsAlive = true
		opp.BoatsAlive = len(StandardBoats())
	}

	gs.IsAlive = true
	return true
}

func (gs *GameState) SetMaxRounds(rounds int) {
	gs.mu.Lock()
	defer gs.mu.Unlock()
	gs.MaxRounds = rounds
}


