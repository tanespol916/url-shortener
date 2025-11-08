package controllers

import (
	"math/rand"
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"github.com/tanespol916/go-url-shortener/database"
	"github.com/tanespol916/go-url-shortener/models"
)

const charset = "abcdefghijklmnopqrstuvwxyzABCDEFGHIJKLMNOPQRSTUVWXYZ0123456789"

func randomCode(n int) string {
	rand.Seed(time.Now().UnixNano())
	b := make([]byte, n)
	for i := range b {
		b[i] = charset[rand.Intn(len(charset))]
	}
	return string(b)
}

func ShortenURL(c *gin.Context) {
	var req struct {
		URL string `json:"url"`
	}
	if err := c.BindJSON(&req); err != nil || req.URL == "" {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL"})
		return
	}

	code := randomCode(6)
	url := models.URL{Code: code, Original: req.URL}
	database.DB.Create(&url)

	c.JSON(http.StatusOK, gin.H{
		"short_url":  "http://localhost:8080/" + code,
		"original":   req.URL,
		"created_at": url.CreatedAt,
	})
}
