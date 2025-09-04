package main

import (
	"chat-app/db"
	"chat-app/handlers"
	"log"
	"net/http"
	"os"
)

func main() {
	if err := db.Connect(); err != nil {
		log.Fatal("DB connection error:", err)
	}

	data, err := os.ReadFile("db/migrations.sql")
	if err != nil {
		log.Fatal("Cannot read migrations:", err)
	}
	if _, err = db.DB.Exec(string(data)); err != nil {
		log.Fatal("Cannot execute migrations:", err)
	}

	http.HandleFunc("/ws", handlers.HandleConnections)
	http.HandleFunc("/register", handlers.HandleRegister)
	http.HandleFunc("/login", handlers.HandleLogin)
	http.Handle("/", http.FileServer(http.Dir("./static")))

	log.Println("Server started at :8080")
	log.Fatal(http.ListenAndServe(":8080", nil))
}
