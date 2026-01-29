
package main

import (
    "net/http"

    "github.com/gin-gonic/gin"
)

func main() {
    r := gin.Default()

    // Basic route
    r.GET("/", func(c *gin.Context) {
        c.String(http.StatusOK, "Welcome to Gin server!")
    })

    // JSON response
    r.GET("/api/hello", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "message":   "Hello World!",
            "framework": "Gin",
            "language":  "Go",
            "status":    "running",
        })
    })

    // URL parameter
    r.GET("/users/:name", func(c *gin.Context) {
        name := c.Param("name")
        c.String(http.StatusOK, "Hello %s!", name)
    })

    // Query string
    r.GET("/search", func(c *gin.Context) {
        query := c.DefaultQuery("q", "nothing searched")
        c.String(http.StatusOK, "You searched for: %s", query)
    })

    // POST example with JSON binding
    r.POST("/echo", func(c *gin.Context) {
        var data struct {
            Name string `json:"name"`
            Age  int    `json:"age"`
        }

        if err := c.ShouldBindJSON(&data); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
            return
        }

        c.JSON(http.StatusOK, gin.H{
            "received_name": data.Name,
            "received_age":  data.Age,
            "message":       "Data received successfully",
        })
    })

    // Run server
    r.Run(":8080") // or just r.Run() → defaults to :8080
}
