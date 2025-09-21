package main 

import (
	"ujikom/config"
	"ujikom/routes"
	"github.com/gorilla/mux"
	"log"
	"net/http"
)

func main() {
	config.InitDB()
	defer config.DB.Close()

	r := mux.NewRouter()

	r.PathPrefix("/static/").Handler(http.StripPrefix("/static/", http.FileServer(http.Dir("./static"))))

	r.HandleFunc("/", func(w http.ResponseWriter, r *http.Request) {
		http.ServeFile(w, r, "./template/index.html")
	})

	routes.SetupRoutes(r)

	log.Println("Server started on :8080")
    log.Fatal(http.ListenAndServe(":8080", r))
}