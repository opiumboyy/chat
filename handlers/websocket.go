package handlers

import (
	"chat-app/db"
	"fmt"
	"log"
	"net/http"

	"github.com/gorilla/websocket"
)

var upgrader = websocket.Upgrader{}

func HandleConnections(w http.ResponseWriter, r *http.Request) {
	upgrader.CheckOrigin = func(r *http.Request) bool { return true }

	ws, err := upgrader.Upgrade(w, r, nil)
	if err != nil {
		log.Println("WebSocket upgrade error:", err)
		return
	}
	defer ws.Close()

	for {
		_, msg, err := ws.ReadMessage()
		if err != nil {
			log.Println("Read error:", err)
			break
		}

		username := r.URL.Query().Get("username")
		fmt.Printf("[%s]: %s\n", username, string(msg))

		_, err = db.DB.Exec("INSERT INTO messages(username, content) VALUES($1, $2)", username, string(msg))
		if err != nil {
			log.Println("DB insert error:", err)
		}

		ws.WriteMessage(websocket.TextMessage, []byte(username+": "+string(msg)))
	}
}
