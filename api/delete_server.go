package api

import (
	"fmt"
	"log"
	"net/http"
	"strconv"

	"matin_server/models"

	"gorm.io/gorm"
)

func DeletePingHandler(db *gorm.DB) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodDelete {
			http.Error(w, "Metod yuborishda xato", http.StatusMethodNotAllowed)
			return
		}

		idStr := r.URL.Path[len("/api/delete_server/"):]
		id, err := strconv.Atoi(idStr)
		if err != nil {
			http.Error(w, "ID noto'g'ri formatda", http.StatusBadRequest)
			return
		}

		var server models.Servers
		if err := db.First(&server, id).Error; err != nil {
			http.Error(w, "Bunday server topilmadi", http.StatusNotFound)
			return
		}

		if err := db.Delete(&server, id).Error; err != nil {
			http.Error(w, "Ochirishda xato", http.StatusInternalServerError)
			return
		} else {
			log.Println("Jadval bazadan ochirildi -> ", server, id)
			w.WriteHeader(http.StatusOK)
			fmt.Fprintf(w, "Server muvaffaqiyatli ochirildi (ID: %d)", id)
		}

	}
}
