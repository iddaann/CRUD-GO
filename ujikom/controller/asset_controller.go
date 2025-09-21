package controllers

import (
    "encoding/json"
    "net/http"
    "strconv"

    "ujikom/models"
	"ujikom/config"
    "github.com/gorilla/mux"
)

func GetAllAssets(w http.ResponseWriter, r *http.Request) {
    assets, err := models.GetAllAssets(config.DB)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }

    // Set header Content-Type ke application/json
    w.Header().Set("Content-Type", "application/json")
    json.NewEncoder(w).Encode(assets)
}

func GetAsset(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id, _ := strconv.Atoi(params["id"])

    asset, err := models.GetAssetByID(config.DB, id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusNotFound)
        return
    }
    json.NewEncoder(w).Encode(asset)
}

func CreateAsset(w http.ResponseWriter, r *http.Request) {
    var asset models.Asset
    json.NewDecoder(r.Body).Decode(&asset)

    id, err := models.CreateAsset(config.DB, asset)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    asset.ID = int(id)
    json.NewEncoder(w).Encode(asset)
}

func UpdateAsset(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id, _ := strconv.Atoi(params["id"])

    var asset models.Asset
    json.NewDecoder(r.Body).Decode(&asset)

    err := models.UpdateAsset(config.DB, id, asset)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    json.NewEncoder(w).Encode(asset)
}

func DeleteAsset(w http.ResponseWriter, r *http.Request) {
    params := mux.Vars(r)
    id, _ := strconv.Atoi(params["id"])

    err := models.DeleteAsset(config.DB, id)
    if err != nil {
        http.Error(w, err.Error(), http.StatusInternalServerError)
        return
    }
    w.WriteHeader(http.StatusNoContent)
}