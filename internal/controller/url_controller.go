package controller

import (
	"fmt"
	"net/http"
	"url-shortener/internal/service"

	"github.com/gin-gonic/gin"
)

type URLController struct {
	service service.URLService
}

func NewURLController(s service.URLService) *URLController {
	return &URLController{service: s}
}

type URLRequest struct {
	URL string `json:"url" binding:"required,url"`
}

func (ctl *URLController) Shorten(c *gin.Context) {
	var req URLRequest
	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": "Invalid URL"})
		return
	}

	short, err := ctl.service.ShortenURL(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Failed to shorten URL"})
		return
	}

	c.JSON(http.StatusOK, gin.H{"short_url": "/r/" + short})
}

func (ctl *URLController) Resolve(c *gin.Context) {
	short := c.Param("short")

	longURL, ok := ctl.service.ResolveURL(short)
	fmt.Print(longURL, "dsdsd")
	if !ok {
		c.JSON(http.StatusNotFound, gin.H{"error": "Short URL not found"})
		return
	}

	c.Redirect(http.StatusMovedPermanently, longURL)
}
