package api

import (
	"encoding/json"
	"log"
	"matin_server/models"
	"net/http"

	"gorm.io/gorm"
)

func AddPingHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Metod yuborishda hato", http.StatusMethodNotAllowed)
			return
		}

		var ping models.Servers
		err := json.NewDecoder(r.Body).Decode(&ping)
		if err != nil {
			http.Error(w, "Jsonni oqishda xato!", http.StatusBadRequest)
			return
		}
		err = db.Create(&ping).Error
		if err != nil {
			http.Error(w, "BAzaga qoshishda hato", http.StatusBadRequest)
			return
		}
		json.NewEncoder(w).Encode(ping)
		log.Println(ping)
	}
}
