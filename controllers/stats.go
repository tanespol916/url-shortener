package controllers

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"
	"github.com/tanespol916/go-url-shortener/database"
	"github.com/tanespol916/go-url-shortener/models"
)

func Redirect(c *gin.Context) {
	code := c.Param("code")

	var url models.URL
	if err := database.DB.First(&url, "code = ?", code).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	// Update analytics
	url.Visits++
	url.LastAccess = time.Now()
	database.DB.Save(&url)

	c.Redirect(http.StatusFound, url.Original)
}

func GetStats(c *gin.Context) {
	code := c.Param("code")
	var url models.URL

	if err := database.DB.First(&url, "code = ?", code).Error; err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	c.JSON(http.StatusOK, gin.H{
		"code":        url.Code,
		"original":    url.Original,
		"visits":      url.Visits,
		"created_at":  url.CreatedAt,
		"last_access": url.LastAccess,
	})
}
