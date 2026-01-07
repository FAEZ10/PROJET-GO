package client

import (
	"battleship/game"
	"bytes"
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strconv"
	"time"
)

type Client struct {
	httpClient *http.Client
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
	Size      int                `json:"size"`
	Grid      [][]game.CellState `json:"grid"`
	LastEvent *game.RandomEvent  `json:"last_event,omitempty"`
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

type StatusResponse struct {
	Alive      bool                `json:"alive"`
	BoatsAlive int                 `json:"boats_alive"`
	BoatsTotal int                 `json:"boats_total"`
	BoardSize  int                 `json:"board_size"`
	Round      int                 `json:"round"`
	MaxRounds  int                 `json:"max_rounds"`
	Profile    *game.PlayerProfile `json:"profile"`
	HitsTaken  int                 `json:"hits_taken"`
}

func NewClient() *Client {
	return &Client{
		httpClient: &http.Client{
			Timeout: 10 * time.Second,
		},
	}
}

func (c *Client) normalizeURL(address string) string {
	if len(address) < 4 || (address[:4] != "http" && address[:5] != "https") {
		address = "http://" + address
	}

	u, err := url.Parse(address)
	if err != nil {
		return address
	}

	if u.Port() == "" {
		u.Host = u.Host + ":8080"
	}

	return u.String()
}

func (c *Client) GetBoard(address string) (*BoardResponse, error) {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/board")
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	var board BoardResponse
	if err := json.NewDecoder(resp.Body).Decode(&board); err != nil {
		return nil, fmt.Errorf("erreur de décodage: %w", err)
	}

	return &board, nil
}

func (c *Client) GetBoats(address string) (*BoatsResponse, error) {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/boats")
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	var boats BoatsResponse
	if err := json.NewDecoder(resp.Body).Decode(&boats); err != nil {
		return nil, fmt.Errorf("erreur de décodage: %w", err)
	}

	return &boats, nil
}

func (c *Client) Hit(address string, x, y int, hitType, attacker string) (*HitResponse, error) {
	baseURL := c.normalizeURL(address)

	req := HitRequest{
		X:        x,
		Y:        y,
		Type:     hitType,
		Attacker: attacker,
	}

	jsonData, err := json.Marshal(req)
	if err != nil {
		return nil, fmt.Errorf("erreur de sérialisation: %w", err)
	}

	resp, err := c.httpClient.Post(baseURL+"/hit", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	var hitResp HitResponse
	if err := json.NewDecoder(resp.Body).Decode(&hitResp); err != nil {
		return nil, fmt.Errorf("erreur de décodage: %w", err)
	}

	return &hitResp, nil
}

func (c *Client) GetHits(address string) ([]game.HitResult, error) {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/hits")
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	var hits []game.HitResult
	if err := json.NewDecoder(resp.Body).Decode(&hits); err != nil {
		return nil, fmt.Errorf("erreur de décodage: %w", err)
	}

	return hits, nil
}

func (c *Client) GetProfile(address string) (*ProfileResponse, error) {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/profile")
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	var profile ProfileResponse
	if err := json.NewDecoder(resp.Body).Decode(&profile); err != nil {
		return nil, fmt.Errorf("erreur de décodage: %w", err)
	}

	return &profile, nil
}

func (c *Client) GetStatus(address string) (*StatusResponse, error) {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/status")
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	var status StatusResponse
	if err := json.NewDecoder(resp.Body).Decode(&status); err != nil {
		return nil, fmt.Errorf("erreur de décodage: %w", err)
	}

	return &status, nil
}

func (c *Client) SendMessage(address, from, content, msgType string) error {
	baseURL := c.normalizeURL(address)

	msg := map[string]string{
		"from":    from,
		"content": content,
		"type":    msgType,
	}

	jsonData, err := json.Marshal(msg)
	if err != nil {
		return fmt.Errorf("erreur de sérialisation: %w", err)
	}

	resp, err := c.httpClient.Post(baseURL+"/message", "application/json", bytes.NewBuffer(jsonData))
	if err != nil {
		return fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()

	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}

	return nil
}

func (c *Client) GetMessages(address string) ([]game.Message, error) {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/messages")
	if err != nil {
		return nil, fmt.Errorf("erreur de connexion: %w", err)
	}
	defer resp.Body.Close()
	
	if resp.StatusCode != http.StatusOK {
		body, _ := io.ReadAll(resp.Body)
		return nil, fmt.Errorf("erreur serveur (%d): %s", resp.StatusCode, string(body))
	}
	
	var result struct {
		Messages []game.Message `json:"messages"`
	}
	
	if err := json.NewDecoder(resp.Body).Decode(&result); err != nil {
		return nil, err
	}
	
	return result.Messages, nil
}


func (c *Client) Ping(address string) bool {
	baseURL := c.normalizeURL(address)
	resp, err := c.httpClient.Get(baseURL + "/status")
	if err != nil {
		return false
	}
	defer resp.Body.Close()
	return resp.StatusCode == http.StatusOK
}

func ParseCoordinates(input string) (int, int, error) {
	if len(input) < 2 {
		return 0, 0, fmt.Errorf("format invalide: utilisez le format A1, B2, etc.")
	}

	col := input[0]
	if col >= 'a' && col <= 'z' {
		col = col - 32
	}
	if col < 'A' || col > 'Z' {
		return 0, 0, fmt.Errorf("colonne invalide: %c", col)
	}
	x := int(col - 'A')

	row := input[1:]
	y, err := strconv.Atoi(row)
	if err != nil {
		return 0, 0, fmt.Errorf("ligne invalide: %s", row)
	}
	y--

	return x, y, nil
}

func FormatCoordinates(x, y int) string {
	col := string(rune('A' + x))
	row := strconv.Itoa(y + 1)
	return col + row
}

