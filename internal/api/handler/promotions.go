package handler

import (
	"net/http"

	"github.com/gin-gonic/gin"
	"project/internal/domain/entity"
)

func (h *Handler) listPromotions(c *gin.Context) {
	page, limit, ok := pagination(c)
	if !ok {
		return
	}
	filter := entity.PromotionFilter{Search: c.Query("search"), Sort: c.Query("sort"), Page: page, Limit: limit}
	value, err := h.deps.Promotions.ListPromotions(c.Request.Context(), filter)
	h.respond(c, toPromotionPageResponse(value), err)
}

func (h *Handler) getPromotion(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	value, err := h.deps.Promotions.GetPromotion(c.Request.Context(), id)
	h.respond(c, toManagedPromotionResponse(value), err)
}

func (h *Handler) createPromotion(c *gin.Context) {
	var input promotionRequest
	if !bindJSON(c, &input) {
		return
	}
	value, err := h.deps.Promotions.SavePromotion(c.Request.Context(), 0, input.toEntity())
	h.respondStatus(c, http.StatusCreated, toManagedPromotionResponse(value), err)
}

func (h *Handler) updatePromotion(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input promotionRequest
	if !bindJSON(c, &input) {
		return
	}
	value, err := h.deps.Promotions.SavePromotion(c.Request.Context(), id, input.toEntity())
	h.respond(c, toManagedPromotionResponse(value), err)
}

func (h *Handler) deletePromotion(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	h.respondStatus(c, http.StatusNoContent, nil, h.deps.Promotions.DeletePromotion(c.Request.Context(), id))
}
