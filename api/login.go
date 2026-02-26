package api

import (
	"encoding/json"
	"matin_server/models"
	"net/http"

	"gorm.io/gorm"
)

type Credentials struct {
	Username string `json:"username"`
	Password string `json:"password"`
}

type LoginResponse struct {
	Role string `json:"role"`
}

func LoginHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Foydalanishga ruxsat yoq", http.StatusMethodNotAllowed)
			return
		}

		var creds Credentials
		err := json.NewDecoder(r.Body).Decode(&creds)
		if err != nil {
			http.Error(w, "Notogri JSON", http.StatusBadRequest)
			return
		}

		var user models.Users
		result := db.Where("username = ? AND password = ?", creds.Username, creds.Password).First(&user)
		if result.Error != nil {
			http.Error(w, "Login yoki parol xato", http.StatusUnauthorized)
			return
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(LoginResponse{Role: user.Role})
	}
}


