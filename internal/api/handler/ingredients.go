package handler

import (
	"encoding/json"
	"net/http"
	"strings"

	"github.com/gin-gonic/gin"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (h *Handler) listIngredients(c *gin.Context) {
	page, limit, ok := pagination(c)
	if !ok {
		return
	}
	filter := entity.IngredientFilter{Page: page, Limit: limit, Search: c.Query("search"), Sort: c.Query("sort")}
	value, err := h.deps.Ingredients.ListIngredients(c.Request.Context(), filter)
	h.respondStatus(c, http.StatusOK, toIngredientPageResponse(value), err)
}

func (h *Handler) getIngredient(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	value, err := h.deps.Ingredients.GetIngredient(c.Request.Context(), id)
	h.respondStatus(c, http.StatusOK, toIngredientResponse(value), err)
}

func (h *Handler) createIngredient(c *gin.Context) {
	var input ingredientRequest
	if !bindJSON(c, &input) {
		return
	}
	value, err := h.deps.Ingredients.CreateIngredient(c.Request.Context(), input.toEntity())
	h.respondStatus(c, http.StatusCreated, toIngredientResponse(value), err)
}

func (h *Handler) updateIngredient(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var input ingredientRequest
	if !bindJSON(c, &input) {
		return
	}
	value, err := h.deps.Ingredients.UpdateIngredient(c.Request.Context(), id, input.toEntity())
	h.respondStatus(c, http.StatusOK, toIngredientResponse(value), err)
}

func (h *Handler) deleteIngredient(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	h.respondStatus(c, http.StatusNoContent, nil, h.deps.Ingredients.DeleteIngredient(c.Request.Context(), id))
}

func (r *ingredientRequest) UnmarshalJSON(data []byte) error {
	var fields map[string]json.RawMessage
	if err := json.Unmarshal(data, &fields); err != nil {
		return err
	}
	if fields == nil {
		return errs.ErrInvalid
	}
	for key, raw := range fields {
		switch strings.ToLower(key) {
		case "name", "calories", "protein", "fat", "carbohydrates", "allergen_ids":
			if string(raw) == "null" {
				return errs.ErrInvalid
			}
		}
	}
	type plain ingredientRequest
	return json.Unmarshal(data, (*plain)(r))
}
