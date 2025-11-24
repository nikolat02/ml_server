package main

import (
    "net/http"
    "github.com/gin-gonic/gin"
)

func main() {
    router := gin.Default()

    router.GET("/health", func(c *gin.Context) {
        c.JSON(http.StatusOK, gin.H{
            "status": "ok",
        })
    })

    router.POST("/predict", func(c *gin.Context) {
        var payload struct {
            Features []float64 `json:"features"`
        }
        if err := c.BindJSON(&payload); err != nil {
            c.JSON(http.StatusBadRequest, gin.H{"error": "invalid payload"})
            return
        }

        // placeholder logic
        prediction := 0.0
        for _, v := range payload.Features {
            prediction += v
        }

        c.JSON(http.StatusOK, gin.H{
            "prediction": prediction,
        })
    })

    router.Run(":8080")
}
