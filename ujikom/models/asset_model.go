package models

import (
    "database/sql"
    // "time"
)

type Asset struct {
    ID          int       `json:"id"`
    Name        string    `json:"name"`
    Description string    `json:"description"`
    Location    string    `json:"location"`
    Status      string    `json:"status"`
    CreatedAt   string `json:"created_at"`
    UpdatedAt   string `json:"updated_at"`
}

func GetAllAssets(db *sql.DB) ([]Asset, error) {
    rows, err := db.Query("SELECT id, name, description, location, status, created_at, updated_at FROM assets")
    if err != nil {
        return nil, err
    }
    defer rows.Close()

    var assets []Asset
    for rows.Next() {
        var a Asset
        err := rows.Scan(&a.ID, &a.Name, &a.Description, &a.Location, &a.Status, &a.CreatedAt, &a.UpdatedAt)
        if err != nil {
            return nil, err
        }
        assets = append(assets, a)
    }
    return assets, nil
}

func GetAssetByID(db *sql.DB, id int) (Asset, error) {
    var a Asset
    err := db.QueryRow("SELECT id, name, description, location, status, created_at, updated_at FROM assets WHERE id = ?", id).Scan(
        &a.ID, &a.Name, &a.Description, &a.Location, &a.Status, &a.CreatedAt, &a.UpdatedAt,
    )
    if err != nil {
        return a, err
    }
    return a, nil
}

func CreateAsset(db *sql.DB, a Asset) (int64, error) {
    result, err := db.Exec("INSERT INTO assets (name, description, location, status) VALUES (?, ?, ?, ?)",
        a.Name, a.Description, a.Location, a.Status)
    if err != nil {
        return 0, err
    }
    return result.LastInsertId()
}

func UpdateAsset(db *sql.DB, id int, a Asset) error {
    _, err := db.Exec("UPDATE assets SET name = ?, description = ?, location = ?, status = ? WHERE id = ?",
        a.Name, a.Description, a.Location, a.Status, id)
    return err
}

func DeleteAsset(db *sql.DB, id int) error {
    _, err := db.Exec("DELETE FROM assets WHERE id = ?", id)
    return err
}