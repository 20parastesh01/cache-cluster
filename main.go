package main

import (
	"cache/handler/controllers"
	"cache/internal/config"
	"cache/internal/helper/http"
	"cache/internal/repositories"
	"cache/internal/services"
	"fmt"

	"github.com/gofiber/fiber/v2"
)

func main() {
	app := fiber.New()
	repository := repositories.NewCacheRepository()
	service := services.NewCacheService(repository)
	controller := controllers.NewCacheController(service, http.NewClient())

	app.Get("/:key", controller.Get)
	app.Post("/:key", controller.Post)

	app.Listen(fmt.Sprintf(":%d", config.NewApp.Port))
}
