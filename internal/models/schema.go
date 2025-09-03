package models

type Schema struct {
    ID          int    `json:"id" db:"id"`
    Name        string `json:"name" db:"name"`
    Description string `json:"description" db:"description"`
    SQL         string `json:"sql" db:"sql_content"`
    CreatedAt   string `json:"created_at" db:"created_at"`
    UpdatedAt   string `json:"updated_at" db:"updated_at"`
}

type SchemaRequest struct {
    Name        string `json:"name"`
    Description string `json:"description"`
    SQL         string `json:"sql"`
}