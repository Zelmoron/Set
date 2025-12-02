package store

import (
	"crypto/rand"
	"encoding/hex"
	"sync"

	"github.com/Zelmoron/Set/internal/models"
)

var (
	users      map[string]*models.User // nickname -> User
	tokens     map[string]*models.User // accessToken -> User
	games      map[int]*models.Game    // gameID -> Game
	usersMutex sync.RWMutex
	gamesMutex sync.RWMutex
	nextGameID int
)

// InitStore initializes the data store
func InitStore() {
	users = make(map[string]*models.User)
	tokens = make(map[string]*models.User)
	games = make(map[int]*models.Game)
	nextGameID = 0
}

// GenerateToken generates a random access token
func GenerateToken() string {
	bytes := make([]byte, 8)
	rand.Read(bytes)
	return hex.EncodeToString(bytes)
}

// CreateUser creates a new user
func CreateUser(nickname, password string) (*models.User, error) {
	usersMutex.Lock()
	defer usersMutex.Unlock()

	if _, exists := users[nickname]; exists {
		return nil, &models.Exception{Message: "Nickname already exists"}
	}

	token := GenerateToken()
	user := &models.User{
		Nickname:    nickname,
		Password:    password,
		AccessToken: token,
		CurrentGame: nil,
	}

	users[nickname] = user
	tokens[token] = user

	return user, nil
}

// GetUserByToken retrieves a user by access token
func GetUserByToken(token string) (*models.User, bool) {
	usersMutex.RLock()
	defer usersMutex.RUnlock()

	user, exists := tokens[token]
	return user, exists
}

// CreateGame creates a new game room
func CreateGame(user *models.User) *models.Game {
	gamesMutex.Lock()
	defer gamesMutex.Unlock()

	gameID := nextGameID
	nextGameID++

	game := &models.Game{
		ID:      gameID,
		Players: make(map[string]*models.Player),
		Deck:    generateDeck(),
		Field:   []models.Card{},
		Status:  "ongoing",
	}

	// Initialize field with 9 cards
	for i := 0; i < 9 && len(game.Deck) > 0; i++ {
		game.Field = append(game.Field, game.Deck[0])
		game.Deck = game.Deck[1:]
	}

	games[gameID] = game

	// Add player to game
	player := &models.Player{
		Name:  user.Nickname,
		Score: 0,
	}
	game.Players[user.AccessToken] = player
	user.CurrentGame = &gameID

	return game
}

// GetGame retrieves a game by ID
func GetGame(gameID int) (*models.Game, bool) {
	gamesMutex.RLock()
	defer gamesMutex.RUnlock()

	game, exists := games[gameID]
	return game, exists
}

// GetAllGames retrieves all games
func GetAllGames() []*models.Game {
	gamesMutex.RLock()
	defer gamesMutex.RUnlock()

	result := make([]*models.Game, 0, len(games))
	for _, game := range games {
		result = append(result, game)
	}
	return result
}

// JoinGame adds a user to an existing game
func JoinGame(gameID int, user *models.User) error {
	gamesMutex.Lock()
	defer gamesMutex.Unlock()

	game, exists := games[gameID]
	if !exists {
		return &models.Exception{Message: "Game not found"}
	}

	// Check if already in game
	if _, inGame := game.Players[user.AccessToken]; !inGame {
		player := &models.Player{
			Name:  user.Nickname,
			Score: 0,
		}
		game.Players[user.AccessToken] = player
	}

	user.CurrentGame = &gameID
	return nil
}

// generateDeck generates a complete Set deck (81 cards)
func generateDeck() []models.Card {
	deck := []models.Card{}
	id := 0

	for color := 1; color <= 3; color++ {
		for shape := 1; shape <= 3; shape++ {
			for fill := 1; fill <= 3; fill++ {
				for count := 1; count <= 3; count++ {
					deck = append(deck, models.Card{
						ID:    id,
						Color: color,
						Shape: shape,
						Fill:  fill,
						Count: count,
					})
					id++
				}
			}
		}
	}

	// Shuffle deck
	for i := len(deck) - 1; i > 0; i-- {
		j := randomInt(i + 1)
		deck[i], deck[j] = deck[j], deck[i]
	}

	return deck
}

// randomInt returns a random integer between 0 and max (exclusive)
func randomInt(max int) int {
	bytes := make([]byte, 1)
	rand.Read(bytes)
	return int(bytes[0]) % max
}
