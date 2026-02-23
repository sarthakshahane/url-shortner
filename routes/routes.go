package routes

import (
	"url-shortner/handlers"

	"github.com/gin-gonic/gin"
)

func RegisterRoutes(r *gin.Engine, h *handlers.URLHandler) {
	r.POST("/shorten", h.ShortenURL)
	r.GET("/:code", h.RedirectURL)
}
