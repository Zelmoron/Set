package main

import (
	"log"
	"net/http"

	"github.com/Zelmoron/Set/internal/handlers"
	"github.com/Zelmoron/Set/internal/store"
	"github.com/gorilla/mux"
)

func main() {
	store.InitStore()

	r := mux.NewRouter()

	// User routes
	r.HandleFunc("/user/register", handlers.RegisterHandler).Methods("POST")

	// Game room routes
	r.HandleFunc("/set/room/create", handlers.CreateRoomHandler).Methods("POST")
	r.HandleFunc("/set/room/list", handlers.ListRoomsHandler).Methods("POST")
	r.HandleFunc("/set/room/enter", handlers.EnterRoomHandler).Methods("POST")

	// In-game routes
	r.HandleFunc("/set/field", handlers.FieldHandler).Methods("POST")
	r.HandleFunc("/set/pick", handlers.PickHandler).Methods("POST")
	r.HandleFunc("/set/add", handlers.AddCardsHandler).Methods("POST")
	r.HandleFunc("/set/scores", handlers.ScoresHandler).Methods("POST")

	// WebSocket route
	r.HandleFunc("/ws/set", handlers.WebSocketHandler)

	// Static files
	r.PathPrefix("/").Handler(http.FileServer(http.Dir("./static")))

	log.Println("Server starting on http://localhost:8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatal(err)
	}
}