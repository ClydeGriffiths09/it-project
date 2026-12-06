package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
)

func (h *Handler) info(c *gin.Context) {
	restaurant, err := h.deps.Showcase.Restaurant(c.Request.Context())
	h.respond(c, toRestaurantResponse(restaurant), err)
}

func (h *Handler) home(c *gin.Context) {
	home, err := h.deps.Showcase.Home(c.Request.Context())
	h.respond(c, toHomeResponse(home), err)
}

func (h *Handler) health(c *gin.Context) {
	c.Status(http.StatusOK)
}

func (h *Handler) notFound(c *gin.Context) {
	errorResponse(c, http.StatusNotFound, "not_found", "Endpoint not found")
}
