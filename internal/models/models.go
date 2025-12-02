package models

// Card represents a card in the Set game
type Card struct {
	ID    int `json:"id"`
	Color int `json:"color"` // 1, 2, 3
	Shape int `json:"shape"` // 1, 2, 3
	Fill  int `json:"fill"`  // 1, 2, 3
	Count int `json:"count"` // 1, 2, 3
}

// User represents a registered user
type User struct {
	Nickname    string
	Password    string
	AccessToken string
	CurrentGame *int
}

// Player represents a player in a game
type Player struct {
	Name  string `json:"name"`
	Score int    `json:"score"`
}

// Game represents a game room
type Game struct {
	ID      int
	Players map[string]*Player // accessToken -> Player
	Deck    []Card
	Field   []Card
	Status  string // "ongoing" or "ended"
}

// BaseResponse is the base response structure
type BaseResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
}

// Exception represents an error in the response
type Exception struct {
	Message string `json:"message"`
}

// Error implements the error interface
func (e *Exception) Error() string {
	return e.Message
}

// RegisterRequest is the registration request
type RegisterRequest struct {
	Nickname string `json:"nickname"`
	Password string `json:"password"`
}

// RegisterResponse is the registration response
type RegisterResponse struct {
	Success     bool        `json:"success"`
	Exception   *Exception  `json:"exception"`
	Nickname    string      `json:"nickname,omitempty"`
	AccessToken string      `json:"accessToken,omitempty"`
}

// TokenRequest is a request with access token
type TokenRequest struct {
	AccessToken string `json:"accessToken"`
}

// CreateRoomResponse is the create room response
type CreateRoomResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
	GameID    *int        `json:"gameId,omitempty"`
}

// GameInfo represents game information
type GameInfo struct {
	ID int `json:"id"`
}

// ListRoomsResponse is the list rooms response
type ListRoomsResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
	Games     []GameInfo  `json:"games,omitempty"`
}

// EnterRoomRequest is the enter room request
type EnterRoomRequest struct {
	AccessToken string `json:"accessToken"`
	GameID      int    `json:"gameId"`
}

// EnterRoomResponse is the enter room response
type EnterRoomResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
	GameID    *int        `json:"gameId,omitempty"`
}

// FieldResponse is the field response
type FieldResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
	Cards     []Card      `json:"cards,omitempty"`
	Status    string      `json:"status,omitempty"`
	Score     int         `json:"score,omitempty"`
}

// PickRequest is the pick request
type PickRequest struct {
	AccessToken string `json:"accessToken"`
	Cards       []int  `json:"cards"`
}

// PickResponse is the pick response
type PickResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
	IsSet     *bool       `json:"isSet,omitempty"`
	Score     int         `json:"score,omitempty"`
}

// ScoresResponse is the scores response
type ScoresResponse struct {
	Success   bool        `json:"success"`
	Exception *Exception  `json:"exception"`
	Users     []Player    `json:"users,omitempty"`
}