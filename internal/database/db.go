package database

import (
    // "database/sql"
    "log"
    _ "github.com/lib/pq"
    "github.com/jmoiron/sqlx"
)

var DB *sqlx.DB

func InitDB() {
    var err error
    // Replace with your Docker DB connection string
    DB, err = sqlx.Connect("postgres", "host=localhost port=5432 user=postgres password=password dbname=schemas sslmode=disable")
    if err != nil {
        log.Fatal("Failed to connect to database:", err)
    }
    
    createTableSQL := `
    CREATE TABLE IF NOT EXISTS schemas (
        id SERIAL PRIMARY KEY,
        name VARCHAR(255) NOT NULL,
        description TEXT,
        sql_content TEXT NOT NULL,
        created_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP,
        updated_at TIMESTAMP DEFAULT CURRENT_TIMESTAMP
    )`
    
    _, err = DB.Exec(createTableSQL)
    if err != nil {
        log.Fatal("Failed to create table:", err)
    }
}