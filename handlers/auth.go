package handlers

import (
	"chat-app/db"
	"chat-app/models"
	"encoding/json"
	"net/http"

	"golang.org/x/crypto/bcrypt"
)

func HandleRegister(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var user models.User
	json.NewDecoder(r.Body).Decode(&user)

	hash, _ := bcrypt.GenerateFromPassword([]byte(user.Password), bcrypt.DefaultCost)

	_, err := db.DB.Exec("INSERT INTO users(username, password_hash) VALUES($1, $2)", user.Username, string(hash))
	if err != nil {
		http.Error(w, "User already exists", http.StatusConflict)
		return
	}

	w.WriteHeader(http.StatusCreated)
}

func HandleLogin(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "Invalid method", http.StatusMethodNotAllowed)
		return
	}

	var user models.User
	json.NewDecoder(r.Body).Decode(&user)

	row := db.DB.QueryRow("SELECT password_hash FROM users WHERE username=$1", user.Username)

	var hash string
	err := row.Scan(&hash)
	if err != nil || bcrypt.CompareHashAndPassword([]byte(hash), []byte(user.Password)) != nil {
		http.Error(w, "Invalid credentials", http.StatusUnauthorized)
		return
	}

	w.WriteHeader(http.StatusOK)
}
