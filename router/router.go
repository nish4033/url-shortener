package router

import (
	"url-shortener/internal/controller"
	"url-shortener/internal/repository"
	"url-shortener/internal/service"

	"github.com/gin-gonic/gin"
)

func SetupRouter() *gin.Engine {
	r := gin.Default()

	// Dependency injection
	repo := repository.NewMemoryRepo()
	svc := service.NewURLService(repo)
	ctrl := controller.NewURLController(svc)

	r.POST("/shorten", ctrl.Shorten)
	r.GET("/r/:short", ctrl.Resolve)

	return r
}
