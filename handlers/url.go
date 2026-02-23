package handlers

import (
	"net/http"
	"url-shortner/models"
	"url-shortner/services"

	"github.com/gin-gonic/gin"
)

type URLHandler struct {
	Service *services.URLService
}

func NewURLHandler(service *services.URLService) *URLHandler {
	return &URLHandler{Service: service}
}

func (h *URLHandler) ShortenURL(c *gin.Context) {
	var req models.ShortenRequest

	if err := c.ShouldBindJSON(&req); err != nil {
		c.JSON(http.StatusBadRequest, gin.H{"error": err.Error()})
		return
	}

	code, err := h.Service.CreateShortURL(req.URL)
	if err != nil {
		c.JSON(http.StatusInternalServerError, gin.H{"error": "Could not create short URL"})
		return
	}

	c.JSON(http.StatusCreated, models.ShortenResponse{
		ShortURL: "http://localhost:8080/" + code,
	})
}

func (h *URLHandler) RedirectURL(c *gin.Context) {
	code := c.Param("code")

	originalURL, err := h.Service.GetOriginalURL(code)
	if err != nil {
		c.JSON(http.StatusNotFound, gin.H{"error": "URL not found"})
		return
	}

	c.Redirect(http.StatusMovedPermanently, originalURL)
}
