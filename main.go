package main

import (
	"fmt"
	"log"
	"matin_server/api"
	"matin_server/config"
	"matin_server/models"
	"net/http"
)

func main() {
	db := config.ConnectDB()

	err := db.AutoMigrate(models.Users{}, models.Servers{})
	if err != nil {
		fmt.Println("Avtomigratsiya xatosi!")
	}
	fmt.Println("jadvaal yasaldi")

	http.HandleFunc("/login", api.LoginHandler(db))

	fs := http.FileServer(http.Dir("./templates"))
	http.Handle("/templates/", http.StripPrefix("/templates/", fs))

	http.HandleFunc("/api/post_server", api.AddPingHandler(db))

	http.HandleFunc("/api/delete_server/", api.DeletePingHandler(db))

	http.HandleFunc("/api/update_server/", api.UpdatePingHandle(db))

	http.HandleFunc("/api/check_ping", api.GetServersStatusHandler(db))

	http.HandleFunc("/api/check_telnet", api.GetTelnetHandler(db))

	http.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./templates/index.html")
	})

	fmt.Println("Server ishga tushdi: http://localhost:8080")
	err = http.ListenAndServe(":8080", nil)
	if err != nil {
		log.Fatal(err)
	}
}
