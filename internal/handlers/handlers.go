package handlers

import (
	"encoding/json"
	"net/http"

	"github.com/Zelmoron/Set/internal/game"
	"github.com/Zelmoron/Set/internal/models"
	"github.com/Zelmoron/Set/internal/store"
	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{
	CheckOrigin: func(r *http.Request) bool {
		return true
	},
}

// RegisterHandler handles user registration
func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	var req models.RegisterRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.RegisterResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, err := store.CreateUser(req.Nickname, req.Password)
	if err != nil {
		respondJSON(w, models.RegisterResponse{
			Success:   false,
			Exception: err.(*models.Exception),
		})
		return
	}

	respondJSON(w, models.RegisterResponse{
		Success:     true,
		Exception:   nil,
		Nickname:    user.Nickname,
		AccessToken: user.AccessToken,
	})
}

// CreateRoomHandler handles game room creation
func CreateRoomHandler(w http.ResponseWriter, r *http.Request) {
	var req models.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.CreateRoomResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.CreateRoomResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	game := store.CreateGame(user)

	respondJSON(w, models.CreateRoomResponse{
		Success:   true,
		Exception: nil,
		GameID:    &game.ID,
	})
}

// ListRoomsHandler handles listing all game rooms
func ListRoomsHandler(w http.ResponseWriter, r *http.Request) {
	var req models.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.ListRoomsResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	_, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.ListRoomsResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	games := store.GetAllGames()
	gameInfos := make([]models.GameInfo, len(games))
	for i, g := range games {
		gameInfos[i] = models.GameInfo{ID: g.ID}
	}

	respondJSON(w, models.ListRoomsResponse{
		Success:   true,
		Exception: nil,
		Games:     gameInfos,
	})
}

// EnterRoomHandler handles entering a game room
func EnterRoomHandler(w http.ResponseWriter, r *http.Request) {
	var req models.EnterRoomRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.EnterRoomResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.EnterRoomResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	if err := store.JoinGame(req.GameID, user); err != nil {
		respondJSON(w, models.EnterRoomResponse{
			Success:   false,
			Exception: err.(*models.Exception),
		})
		return
	}

	respondJSON(w, models.EnterRoomResponse{
		Success:   true,
		Exception: nil,
		GameID:    &req.GameID,
	})
}

// FieldHandler handles retrieving the game field
func FieldHandler(w http.ResponseWriter, r *http.Request) {
	var req models.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.FieldResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.FieldResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	if user.CurrentGame == nil {
		respondJSON(w, models.FieldResponse{
			Success:   false,
			Exception: &models.Exception{Message: "User is not in a game"},
		})
		return
	}

	g, exists := store.GetGame(*user.CurrentGame)
	if !exists {
		respondJSON(w, models.FieldResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Game not found"},
		})
		return
	}

	player, _ := g.Players[req.AccessToken]
	score := 0
	if player != nil {
		score = player.Score
	}

	respondJSON(w, models.FieldResponse{
		Success:   true,
		Exception: nil,
		Cards:     g.Field,
		Status:    g.Status,
		Score:     score,
	})
}

// PickHandler handles picking cards to form a set
func PickHandler(w http.ResponseWriter, r *http.Request) {
	var req models.PickRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.PickResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.PickResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	if user.CurrentGame == nil {
		respondJSON(w, models.PickResponse{
			Success:   false,
			Exception: &models.Exception{Message: "User is not in a game"},
		})
		return
	}

	g, exists := store.GetGame(*user.CurrentGame)
	if !exists {
		respondJSON(w, models.PickResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Game not found"},
		})
		return
	}

	if len(req.Cards) != 3 {
		respondJSON(w, models.PickResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Must pick exactly 3 cards"},
		})
		return
	}

	cards, indices := game.FindCardsByIDs(g.Field, req.Cards)
	if len(cards) != 3 {
		respondJSON(w, models.PickResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid card IDs"},
		})
		return
	}

	isSet := game.IsValidSet(cards[0], cards[1], cards[2])
	player := g.Players[req.AccessToken]

	if isSet {
		// Valid set - add points
		player.Score++

		// Remove cards from field
		g.Field = game.RemoveCardsFromField(g.Field, indices)

		// Add new cards from deck if needed (maintain at least 9 cards if deck has cards)
		if len(g.Field) < 9 && len(g.Deck) > 0 {
			cardsToAdd := 9 - len(g.Field)
			if cardsToAdd > len(g.Deck) {
				cardsToAdd = len(g.Deck)
			}
			g.Field, g.Deck = game.AddCardsToField(g.Field, g.Deck, cardsToAdd)
		}

		// Check if game should end
		if game.CheckGameEnd(g.Field, g.Deck) {
			g.Status = "ended"
		}
	} else {
		// Invalid set - subtract points
		player.Score--
	}

	isSetPtr := isSet
	respondJSON(w, models.PickResponse{
		Success:   true,
		Exception: nil,
		IsSet:     &isSetPtr,
		Score:     player.Score,
	})
}

// AddCardsHandler handles adding cards to the field
func AddCardsHandler(w http.ResponseWriter, r *http.Request) {
	var req models.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.BaseResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.BaseResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	if user.CurrentGame == nil {
		respondJSON(w, models.BaseResponse{
			Success:   false,
			Exception: &models.Exception{Message: "User is not in a game"},
		})
		return
	}

	g, exists := store.GetGame(*user.CurrentGame)
	if !exists {
		respondJSON(w, models.BaseResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Game not found"},
		})
		return
	}

	if len(g.Deck) == 0 {
		respondJSON(w, models.BaseResponse{
			Success:   false,
			Exception: &models.Exception{Message: "No more cards in deck"},
		})
		return
	}

	// Add 3 cards to field
	g.Field, g.Deck = game.AddCardsToField(g.Field, g.Deck, 3)

	respondJSON(w, models.BaseResponse{
		Success:   true,
		Exception: nil,
	})
}

// ScoresHandler handles retrieving player scores
func ScoresHandler(w http.ResponseWriter, r *http.Request) {
	var req models.TokenRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		respondJSON(w, models.ScoresResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid request format"},
		})
		return
	}

	user, exists := store.GetUserByToken(req.AccessToken)
	if !exists {
		respondJSON(w, models.ScoresResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Invalid access token"},
		})
		return
	}

	if user.CurrentGame == nil {
		respondJSON(w, models.ScoresResponse{
			Success:   false,
			Exception: &models.Exception{Message: "User is not in a game"},
		})
		return
	}

	g, exists := store.GetGame(*user.CurrentGame)
	if !exists {
		respondJSON(w, models.ScoresResponse{
			Success:   false,
			Exception: &models.Exception{Message: "Game not found"},
		})
		return
	}

	players := make([]models.Player, 0, len(g.Players))
	for _, player := range g.Players {
		players = append(players, *player)
	}

	respondJSON(w, models.ScoresResponse{
		Success:   true,
		Exception: nil,
		Users:     players,
	})
}

// WebSocketHandler handles WebSocket connections
func WebSocketHandler(w http.ResponseWriter, r *http.Request) {
	conn, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		return
	}
	defer conn.Close()

	// Wait for token
	_, message, err := conn.ReadMessage()
	if err != nil {
		return
	}

	token := string(message)
	user, exists := store.GetUserByToken(token)
	if !exists {
		conn.WriteJSON(map[string]interface{}{
			"error": "Invalid access token",
		})
		return
	}

	// Send confirmation
	conn.WriteJSON(map[string]interface{}{
		"status":   "connected",
		"nickname": user.Nickname,
	})

	// Keep connection alive and handle messages
	for {
		_, _, err := conn.ReadMessage()
		if err != nil {
			break
		}
	}
}

// respondJSON writes a JSON response
func respondJSON(w http.ResponseWriter, data interface{}) {
	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(data)
}