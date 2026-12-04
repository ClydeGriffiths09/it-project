package handler

import (
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project/internal/domain/entity"
)

func managedDish(d entity.Dish) managedDishResponse {
	return managedDishResponse{Dish: d, StoppedUntil: d.StoppedUntil, SignatureSince: d.SignatureSince}
}

func adminID(c *gin.Context) int64 { v, _ := c.Get(adminContextKey); return v.(entity.Admin).ID }

func (h *Handler) adminDishes(c *gin.Context) {
	f := entity.DishFilter{Page: 1, Limit: 20, Status: c.Query("status"), Search: c.Query("search"), Sort: c.Query("sort")}
	for key, dst := range map[string]*int{"page": &f.Page, "limit": &f.Limit} {
		if value, ok := c.GetQuery(key); ok {
			n, err := strconv.Atoi(value)
			if err != nil || n < 1 || (key == "limit" && n > 100) || (key == "page" && n > 1000000) {
				invalid(c)
				return
			}
			*dst = n
		}
	}
	if v, ok := c.GetQuery("category_id"); ok {
		n, err := strconv.ParseInt(v, 10, 64)
		if err != nil || n < 1 {
			invalid(c)
			return
		}
		f.CategoryID = n
	}
	switch f.Status {
	case "", "active", "stopped", "archived":
	default:
		invalid(c)
		return
	}
	switch f.Sort {
	case "", "name", "-name", "price", "-price", "newest":
	default:
		invalid(c)
		return
	}
	page, err := h.dishService.ListDishes(c.Request.Context(), f)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	items := make([]managedDishResponse, 0, len(page.Items))
	for _, dish := range page.Items {
		items = append(items, managedDish(dish))
	}
	c.JSON(http.StatusOK, gin.H{"items": items, "page": page.Page, "limit": page.Limit})
}

func (h *Handler) adminDish(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	d, err := h.dishService.GetDish(c.Request.Context(), id)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	c.JSON(http.StatusOK, managedDish(d))
}

func (h *Handler) createDish(c *gin.Context) { h.saveDish(c, 0) }

func (h *Handler) updateDish(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	h.saveDish(c, id)
}

func (h *Handler) saveDish(c *gin.Context, id int64) {
	var request dishRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		invalid(c)
		return
	}
	d := request.dish()
	saved, err := h.dishService.SaveDish(c.Request.Context(), adminID(c), id, d)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	status := http.StatusOK
	if id == 0 {
		status = http.StatusCreated
	}
	c.JSON(status, gin.H{"id": saved})
}

func (h *Handler) dishState(c *gin.Context, state string) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	var body dishStateRequest
	if c.ShouldBindJSON(&body) != nil || body.Enabled == nil {
		invalid(c)
		return
	}
	if err := h.dishService.SetDishState(c.Request.Context(), adminID(c), id, state, *body.Enabled); err != nil {
		h.respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) stopDish(c *gin.Context) { h.dishState(c, "stop") }

func (h *Handler) archiveDish(c *gin.Context) { h.dishState(c, "archive") }

func (h *Handler) deleteDish(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	keys, err := h.dishService.DeleteDish(c.Request.Context(), adminID(c), id)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	h.media.Cleanup(c.Request.Context(), keys)
	c.Status(http.StatusNoContent)
}
