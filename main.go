package main

import (
    "log"
    // "net/http"
    "db-node-editor/internal/handlers"
    "db-node-editor/internal/database"
    "github.com/gin-gonic/gin"
)

func main() {
    database.InitDB()
    
    r := gin.Default()
    r.Static("/static", "./web")
    r.GET("/", func(c *gin.Context) {
        c.File("./web/index.html")
    })
    
    api := r.Group("/api")
    {
        api.GET("/schemas", handlers.GetSchemas)
        api.POST("/schemas", handlers.CreateSchema)
        api.PUT("/schemas/:id", handlers.UpdateSchema)
        api.DELETE("/schemas/:id", handlers.DeleteSchema)
    }
    
    log.Println("Server starting on :8080")
    r.Run(":8080")
}