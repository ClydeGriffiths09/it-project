package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"

	"project/internal/domain/entity"
)

func (h *Handler) listAllergens(c *gin.Context) {
	page, limit, ok := pagination(c)
	if !ok {
		return
	}
	filter := entity.AllergenFilter{Page: page, Limit: limit, Search: c.Query("search"), Sort: c.Query("sort")}
	value, err := h.deps.Allergens.ListAllergens(c.Request.Context(), filter)
	h.respondStatus(c, http.StatusOK, toAllergenPageResponse(value), err)
}

func (h *Handler) getAllergen(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	value, err := h.deps.Allergens.GetAllergen(c.Request.Context(), id)
	h.respondStatus(c, http.StatusOK, toAllergenResponse(value), err)
}

func (h *Handler) createAllergen(c *gin.Context) {
	var input allergenRequest
	if !bindJSON(c, &input) {
		return
	}
	value, err := h.deps.Allergens.CreateAllergen(c.Request.Context(), input.toEntity())
	h.respondStatus(c, http.StatusCreated, toAllergenResponse(value), err)
}

func (h *Handler) updateAllergen(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input allergenRequest
	if !bindJSON(c, &input) {
		return
	}
	value, err := h.deps.Allergens.UpdateAllergen(c.Request.Context(), id, input.toEntity())
	h.respondStatus(c, http.StatusOK, toAllergenResponse(value), err)
}

func (h *Handler) deleteAllergen(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	h.respondStatus(c, http.StatusNoContent, nil, h.deps.Allergens.DeleteAllergen(c.Request.Context(), id))
}
