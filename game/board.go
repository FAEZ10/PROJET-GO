package game

import (
	"fmt"
	"math/rand"
	"sync"
	"time"
)

type CellState int

const (
	Empty     CellState = 0
	Water     CellState = 1
	Hit       CellState = 2
	Ship      CellState = 3
	Sunk      CellState = 4
	Paralyzed CellState = 5
)

type HitResult struct {
	X         int       `json:"x"`
	Y         int       `json:"y"`
	Result    CellState `json:"result"`
	ShipSunk  bool      `json:"ship_sunk"`
	ShipName  string    `json:"ship_name,omitempty"`
	Timestamp time.Time `json:"timestamp"`
	Attacker  string    `json:"attacker,omitempty"`
}

type Boat struct {
	Name      string     `json:"name"`
	Size      int        `json:"size"`
	Positions []Position `json:"positions"`
	Hits      []bool     `json:"hits"`
}

type Position struct {
	X int `json:"x"`
	Y int `json:"y"`
}

func (b *Boat) IsSunk() bool {
	for _, hit := range b.Hits {
		if !hit {
			return false
		}
	}
	return true
}

type Board struct {
	Size      int           `json:"size"`
	Grid      [][]CellState `json:"grid"`
	Boats     []*Boat       `json:"boats"`
	HitsLog   []HitResult   `json:"hits_log"`
	mu        sync.RWMutex
	paralyzed map[Position]time.Time
}

type RandomEvent struct {
	Type      string    `json:"type"`
	Message   string    `json:"message"`
	Positions []Position `json:"positions,omitempty"`
	Timestamp time.Time `json:"timestamp"`
}

func StandardBoats() []struct {
	Name string
	Size int
} {
	return []struct {
		Name string
		Size int
	}{
		{"Porte-avions", 5},
		{"Croiseur", 4},
		{"Contre-torpilleur", 3},
		{"Sous-marin", 3},
		{"Torpilleur", 2},
	}
}

func NewBoard(size int) *Board {
	grid := make([][]CellState, size)
	for i := range grid {
		grid[i] = make([]CellState, size)
	}

	board := &Board{
		Size:      size,
		Grid:      grid,
		Boats:     make([]*Boat, 0),
		HitsLog:   make([]HitResult, 0),
		paralyzed: make(map[Position]time.Time),
	}

	return board
}

func (b *Board) PlaceBoatsRandomly() {
	b.mu.Lock()
	defer b.mu.Unlock()

	boats := StandardBoats()

	for _, boatConfig := range boats {
		placed := false
		attempts := 0
		maxAttempts := 1000

		for !placed && attempts < maxAttempts {
			attempts++

			horizontal := rand.Intn(2) == 0

			var x, y int
			if horizontal {
				x = rand.Intn(b.Size - boatConfig.Size + 1)
				y = rand.Intn(b.Size)
			} else {
				x = rand.Intn(b.Size)
				y = rand.Intn(b.Size - boatConfig.Size + 1)
			}

			canPlace := true
			positions := make([]Position, boatConfig.Size)

			for i := 0; i < boatConfig.Size; i++ {
				var px, py int
				if horizontal {
					px = x + i
					py = y
				} else {
					px = x
					py = y + i
				}

				if b.Grid[py][px] != Empty {
					canPlace = false
					break
				}
				positions[i] = Position{X: px, Y: py}
			}

			if canPlace {
				boat := &Boat{
					Name:      boatConfig.Name,
					Size:      boatConfig.Size,
					Positions: positions,
					Hits:      make([]bool, boatConfig.Size),
				}

				for _, pos := range positions {
					b.Grid[pos.Y][pos.X] = Ship
				}

				b.Boats = append(b.Boats, boat)
				placed = true
			}
		}

		if !placed {
			fmt.Printf("Impossible de placer le bateau %s apres %d tentatives\n", boatConfig.Name, maxAttempts)
		}
	}
}

func (b *Board) Hit(x, y int, attacker string) HitResult {
	b.mu.Lock()
	defer b.mu.Unlock()

	result := HitResult{
		X:         x,
		Y:         y,
		Timestamp: time.Now(),
		Attacker:  attacker,
	}

	if x < 0 || x >= b.Size || y < 0 || y >= b.Size {
		result.Result = Water
		return result
	}

	pos := Position{X: x, Y: y}
	if expiry, ok := b.paralyzed[pos]; ok {
		if time.Now().Before(expiry) {
			result.Result = Paralyzed
			b.HitsLog = append(b.HitsLog, result)
			return result
		}
		delete(b.paralyzed, pos)
	}

	cell := b.Grid[y][x]

	switch cell {
	case Empty:
		b.Grid[y][x] = Water
		result.Result = Water
	case Ship:
		b.Grid[y][x] = Hit
		result.Result = Hit

		for _, boat := range b.Boats {
			for i, boatPos := range boat.Positions {
				if boatPos.X == x && boatPos.Y == y {
					boat.Hits[i] = true
					if boat.IsSunk() {
						result.ShipSunk = true
						result.ShipName = boat.Name
						for _, p := range boat.Positions {
							b.Grid[p.Y][p.X] = Sunk
						}
					}
					break
				}
			}
		}
	case Water, Hit, Sunk:
		result.Result = cell
	}

	b.HitsLog = append(b.HitsLog, result)
	return result
}

func (b *Board) SpecialHit(x, y int, hitType string, attacker string) []HitResult {
	var positions []Position

	switch hitType {
	case "cross":
		positions = []Position{
			{X: x, Y: y},
			{X: x - 1, Y: y},
			{X: x + 1, Y: y},
			{X: x, Y: y - 1},
			{X: x, Y: y + 1},
		}
	case "paralyze":
		b.mu.Lock()
		expiry := time.Now().Add(30 * time.Second)
		for dy := -1; dy <= 1; dy++ {
			for dx := -1; dx <= 1; dx++ {
				pos := Position{X: x + dx, Y: y + dy}
				if pos.X >= 0 && pos.X < b.Size && pos.Y >= 0 && pos.Y < b.Size {
					b.paralyzed[pos] = expiry
				}
			}
		}
		b.mu.Unlock()
		return []HitResult{{X: x, Y: y, Result: Paralyzed, Timestamp: time.Now(), Attacker: attacker}}
	default:
		positions = []Position{{X: x, Y: y}}
	}

	results := make([]HitResult, 0)
	for _, pos := range positions {
		if pos.X >= 0 && pos.X < b.Size && pos.Y >= 0 && pos.Y < b.Size {
			result := b.Hit(pos.X, pos.Y, attacker)
			results = append(results, result)
		}
	}

	return results
}

func (b *Board) MoveBoats() bool {
	b.mu.Lock()
	defer b.mu.Unlock()

	moved := false

	for _, boat := range b.Boats {
		if boat.IsSunk() {
			continue
		}

		direction := rand.Intn(4)
		dx, dy := 0, 0
		switch direction {
		case 0:
			dy = -1
		case 1:
			dy = 1
		case 2:
			dx = -1
		case 3:
			dx = 1
		}

		canMove := true
		for _, pos := range boat.Positions {
			newX := pos.X + dx
			newY := pos.Y + dy

			if newX < 0 || newX >= b.Size || newY < 0 || newY >= b.Size {
				canMove = false
				break
			}

			cell := b.Grid[newY][newX]
			if cell != Empty && cell != Ship && cell != Hit {
				canMove = false
				break
			}

			for _, otherBoat := range b.Boats {
				if otherBoat == boat {
					continue
				}
				for _, otherPos := range otherBoat.Positions {
					if otherPos.X == newX && otherPos.Y == newY {
						canMove = false
						break
					}
				}
				if !canMove {
					break
				}
			}
			if !canMove {
				break
			}
		}

		if canMove {
			for i, pos := range boat.Positions {
				if boat.Hits[i] {
					b.Grid[pos.Y][pos.X] = Hit
				} else {
					b.Grid[pos.Y][pos.X] = Empty
				}
			}

			for i, pos := range boat.Positions {
				newX := pos.X + dx
				newY := pos.Y + dy
				if boat.Hits[i] {
					b.Grid[newY][newX] = Hit
				} else {
					b.Grid[newY][newX] = Ship
				}
				boat.Positions[i] = Position{X: newX, Y: newY}
			}

			moved = true
		}
	}

	return moved
}

func (b *Board) TriggerRandomEvent() *RandomEvent {
	b.mu.Lock()
	defer b.mu.Unlock()

	eventType := rand.Intn(2)
	var event *RandomEvent

	switch eventType {
	case 0:
		event = &RandomEvent{
			Type:      "tornado",
			Message:   "Une tornade frappe la zone ! Les bateaux sont deplaces !",
			Timestamp: time.Now(),
		}

	case 1:
		event = &RandomEvent{
			Type:      "storm",
			Message:   "Une tempete revele une partie de la carte !",
			Timestamp: time.Now(),
		}
		positions := make([]Position, 0)
		for i := 0; i < 3; i++ {
			x := rand.Intn(b.Size)
			y := rand.Intn(b.Size)
			positions = append(positions, Position{X: x, Y: y})
		}
		event.Positions = positions
	}

	return event
}

func (b *Board) GetBoatsAlive() int {
	b.mu.RLock()
	defer b.mu.RUnlock()

	count := 0
	for _, boat := range b.Boats {
		if !boat.IsSunk() {
			count++
		}
	}
	return count
}

func (b *Board) GetBoardState() [][]CellState {
	b.mu.RLock()
	defer b.mu.RUnlock()

	state := make([][]CellState, b.Size)
	for i := range state {
		state[i] = make([]CellState, b.Size)
		for j := range state[i] {
			cell := b.Grid[i][j]
			if cell == Ship {
				state[i][j] = Empty
			} else {
				state[i][j] = cell
			}
		}
	}
	return state
}

func (b *Board) GetFullBoardState() [][]CellState {
	b.mu.RLock()
	defer b.mu.RUnlock()

	state := make([][]CellState, b.Size)
	for i := range state {
		state[i] = make([]CellState, b.Size)
		copy(state[i], b.Grid[i])
	}
	return state
}

func (b *Board) GetHitsLog() []HitResult {
	b.mu.RLock()
	defer b.mu.RUnlock()

	log := make([]HitResult, len(b.HitsLog))
	copy(log, b.HitsLog)
	return log
}

func (b *Board) IsGameOver() bool {
	return b.GetBoatsAlive() == 0
}

func (b *Board) GetBoatsList() []map[string]interface{} {
	b.mu.RLock()
	defer b.mu.RUnlock()

	boats := make([]map[string]interface{}, len(b.Boats))
	for i, boat := range b.Boats {
		hits := 0
		for _, h := range boat.Hits {
			if h {
				hits++
			}
		}
		boats[i] = map[string]interface{}{
			"name":  boat.Name,
			"size":  boat.Size,
			"hits":  hits,
			"sunk":  boat.IsSunk(),
			"alive": !boat.IsSunk(),
		}
	}
	return boats
}

