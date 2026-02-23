package main

import (
	"url-shortner/config"
	"url-shortner/handlers"
	"url-shortner/repository"
	"url-shortner/routes"
	"url-shortner/services"

	"github.com/gin-gonic/gin"
)

func main() {
	config.ConnectDB()

	repo := repository.NewURLRepository(config.DB)
	service := services.NewURLService(repo)
	handler := handlers.NewURLHandler(service)

	r := gin.Default()
	routes.RegisterRoutes(r, handler)
	r.Run(":8080")
}
