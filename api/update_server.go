package api

import (
	"encoding/json"
	"log"
	"matin_server/models"
	"net/http"
	"strconv"

	"gorm.io/gorm"
)

func UpdatePingHandle(db *gorm.DB) http.HandlerFunc{
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPut{
			http.Error(w, "metod tovulmadi", http.StatusMethodNotAllowed )
		}

		idStr := r.URL.Path[len("/api/delete_server/"):]
		log.Println("idstr -> ", idStr)
		id, err := strconv.Atoi(idStr)
		if err != nil {
			log.Println("Xatolikk id da", id)
			http.Error(w, "Id hatooo", http.StatusBadRequest)
			return 
		}
		var server models.Servers
		if err := db.First(&server, id).Error; err != nil{
			http.Error(w, "id topilmadi", http.StatusNotFound)
			return 
		}
		var upDate models.Servers
		if err := json.NewDecoder(r.Body).Decode(&upDate); err != nil {
			http.Error(w, "Jsonni parse qilishda xato", http.StatusBadRequest)
			return 
		}
		server.Name = upDate.Name
		server.Adress = upDate.Adress
		server.IsActive = upDate.IsActive
		if err := db.Save(&server).Error; err != nil{
			http.Error(w, "Yangilashda hato", http.StatusInternalServerError)
			return 
		} 
		w.WriteHeader(http.StatusOK)
	}
}