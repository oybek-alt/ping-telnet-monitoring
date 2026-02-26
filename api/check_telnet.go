package api

import (
	"encoding/json"
	"fmt"
	"matin_server/models"
	"net"
	"net/http"
	"time"

	"gorm.io/gorm"
)

func checkTelnet(address string, port int) bool {
	conn, err := net.DialTimeout("tcp", fmt.Sprintf("%s:%d", address, port), 3*time.Second)
	if err != nil {
		return false
	}
	defer conn.Close()
	return true
}

func GetTelnetHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var servers []models.Servers
		db.Where("type = ?", "telnet").Find(&servers)

		type Result struct {
			Id     int    `json:"id"`
			Name   string `json:"name"`
			Adress string `json:"adress"`
			Port   int    `json:"port"`
			Status string `json:"status"`
			Active bool   `json:"active"`
		}

		var results []Result
		for _, s := range servers {
			status := "Offline"
			if checkTelnet(s.Adress, s.Port) {
				status = "Online"
			}
			results = append(results, Result{
				Id:     s.Id,
				Name:   s.Name,
				Adress: s.Adress,
				Port:   s.Port,
				Status: status,
				Active: s.IsActive,
			})
		}

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}
