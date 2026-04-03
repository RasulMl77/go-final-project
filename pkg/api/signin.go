package api

import (
	"encoding/json"
	"net/http"
	"os"
)

type signInReq struct {
	Password string `json:"password"`
}

func signInHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		http.Error(w, "method not allowed", http.StatusMethodNotAllowed)
		return
	}

	// если пароль не задан — аутентификация выключена
	pass := os.Getenv("TODO_PASSWORD")
	if pass == "" {
		writeJson(w, map[string]string{"token": ""})
		return
	}

	var req signInReq
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil {
		writeJson(w, map[string]string{"error": "Некорректный JSON"})
		return
	}

	if req.Password != pass {
		writeJson(w, map[string]string{"error": "Неверный пароль"})
		return
	}

	j, err := createJWT(pass)
	if err != nil {
		writeJson(w, map[string]string{"error": err.Error()})
		return
	}

	writeJson(w, map[string]string{"token": j})
}

