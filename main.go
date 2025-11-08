package main

import (
	"github.com/tanespol916/go-url-shortener/database"
	"github.com/tanespol916/go-url-shortener/models"
	"github.com/tanespol916/go-url-shortener/routes"
)

func main() {
	database.ConnectDatabase()
	database.DB.AutoMigrate(&models.URL{})

	r := routes.SetupRouter()
	r.Run(":8080")
}
