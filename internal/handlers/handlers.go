package handlers

import (
    "net/http"
    "db-node-editor/internal/database"
    "db-node-editor/internal/models"
    "github.com/gin-gonic/gin"
)

func GetSchemas(c *gin.Context) {
    var schemas []models.Schema
    err := database.DB.Select(&schemas, "SELECT * FROM schemas ORDER BY created_at DESC")
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.JSON(http.StatusOK, schemas)
}

func CreateSchema(c *gin.Context) {
    var req models.SchemaRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    var schema models.Schema
    err := database.DB.QueryRow(
        "INSERT INTO schemas (name, description, sql_content) VALUES ($1, $2, $3) RETURNING id, created_at, updated_at",
        req.Name, req.Description, req.SQL,
    ).Scan(&schema.ID, &schema.CreatedAt, &schema.UpdatedAt)
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    schema.Name = req.Name
    schema.Description = req.Description
    schema.SQL = req.SQL
    
    c.JSON(http.StatusCreated, schema)
}

func UpdateSchema(c *gin.Context) {
    id := c.Param("id")
    var req models.SchemaRequest
    if err := c.ShouldBindJSON(&req); err != nil {
        c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
        return
    }

    _, err := database.DB.Exec(
        "UPDATE schemas SET name=$1, description=$2, sql_content=$3, updated_at=CURRENT_TIMESTAMP WHERE id=$4",
        req.Name, req.Description, req.SQL, id,
    )
    
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    
    c.Status(http.StatusOK)
}

func DeleteSchema(c *gin.Context) {
    id := c.Param("id")
    _, err := database.DB.Exec("DELETE FROM schemas WHERE id=$1", id)
    if err != nil {
        c.JSON(http.StatusInternalServerError, gin.H{"error": err.Error()})
        return
    }
    c.Status(http.StatusOK)
}