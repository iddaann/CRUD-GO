package routes

import (
	"ujikom/controller"
	"github.com/gorilla/mux"
)

func SetupRoutes(r *mux.Router) {
    r.HandleFunc("/assets", controllers.GetAllAssets).Methods("GET")
    r.HandleFunc("/assets/{id}", controllers.GetAsset).Methods("GET")
    r.HandleFunc("/assets", controllers.CreateAsset).Methods("POST")
    r.HandleFunc("/assets/{id}", controllers.UpdateAsset).Methods("PUT")
    r.HandleFunc("/assets/{id}", controllers.DeleteAsset).Methods("DELETE")
}