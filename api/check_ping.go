package api

import (
	"encoding/json"
	"matin_server/models"
	"net/http"
	"os/exec"
	"sort"
	"strings"
	"sync"

	"github.com/axgle/mahonia"
	"gorm.io/gorm"
)

func ping(ip string) string {
	cmd := exec.Command("ping", "-n", "1", ip)
	out, _ := cmd.CombinedOutput()
	outStr := mahonia.NewDecoder("cp866").ConvertString(string(out))

	if strings.Contains(outStr, "TTL=") || strings.Contains(outStr, "ttl=") {
		return "Online"
	}
	return "Offline"
}

type ServerStatus struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	Address string `json:"address"`
	Status  string `json:"status"`
	Active  bool   `json:"active"`
}

func GetServersStatusHandler(db *gorm.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var servers []models.Servers
		if err := db.Find(&servers).Error; err != nil {
			http.Error(w, "Database error", 500)
			return
		}

		var wg sync.WaitGroup
		results := make([]ServerStatus, len(servers))
		var mu sync.Mutex
		for i, s := range servers {
			wg.Add(1)
			go func(x int, y models.Servers) {
				defer wg.Done()

				if !y.IsActive {
					results[x] = ServerStatus{
						ID:      y.Id,
						Name:    y.Name,
						Address: y.Adress,
						Active:  y.IsActive,
						Status:  "Ne Udalos",
					}
					return
				}
				status1 := ping(y.Adress)

				isOnly := (status1 == "Online")
				mu.Lock()
				db.Model(&models.Servers{}).
					Where("id = ?", y.Id).
					Update("status", isOnly)
				mu.Unlock()

				results[x] = ServerStatus{
					ID:      y.Id,
					Name:    y.Name,
					Address: y.Adress,
					Active:  y.IsActive,
					Status:  status1,
				}
			}(i, s)
		}
		wg.Wait()

		sort.Slice(results, func(i, j int) bool {
			return results[i].ID < results[j].ID
		})

		w.Header().Set("Content-Type", "application/json")
		json.NewEncoder(w).Encode(results)
	}
}
