package handler

import (
	"context"
	"errors"
	"github.com/gin-gonic/gin"
	"net/http"
	"project/internal/domain/entity"
	"project/internal/domain/errs"
	"strconv"
)

type CategoryAdminService interface {
	Categories(context.Context, entity.CategoryFilter) (entity.CategoryPage, error)
	Category(context.Context, int64) (entity.Category, error)
	CreateCategory(context.Context, entity.CategoryInput) (entity.Category, error)
	UpdateCategory(context.Context, int64, entity.CategoryInput) (entity.Category, error)
	DeleteCategory(context.Context, int64) error
}

// RegisterCategoryAdmin requires the caller to supply the real session middleware.
func (h *Handler) RegisterCategoryAdmin(router *gin.Engine, s CategoryAdminService, auth gin.HandlerFunc) {
	if auth == nil {
		panic("admin session middleware required")
	}
	g := router.Group("/api/v1/admin/categories", auth)
	reply := func(c *gin.Context, status int, v any, err error) {
		if err == nil {
			if status == 204 {
				c.Status(status)
			} else {
				c.JSON(status, v)
			}
			return
		}
		switch {
		case errors.Is(err, errs.ErrInvalid):
			invalid(c)
		case errors.Is(err, errs.ErrCategoryUsed):
			c.JSON(409, gin.H{"error": gin.H{"code": "category_in_use", "message": "Category contains dishes"}})
		case errors.Is(err, errs.ErrCategoryName):
			c.JSON(409, gin.H{"error": gin.H{"code": "category_name_exists", "message": "Category name already exists"}})
		default:
			h.respond(c, nil, err)
		}
	}
	g.GET("", func(c *gin.Context) {
		f := entity.CategoryFilter{Page: 1, Limit: 20, Search: c.Query("search"), Sort: c.Query("sort")}
		for k, p := range map[string]*int{"page": &f.Page, "limit": &f.Limit} {
			if v, ok := c.GetQuery(k); ok {
				n, e := strconv.Atoi(v)
				if e != nil {
					invalid(c)
					return
				}
				*p = n
			}
		}
		v, e := s.Categories(c.Request.Context(), f)
		reply(c, 200, v, e)
	})
	g.GET("/:id", func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			return
		}
		v, e := s.Category(c.Request.Context(), id)
		reply(c, 200, v, e)
	})
	g.POST("", func(c *gin.Context) {
		var in entity.CategoryInput
		if c.ShouldBindJSON(&in) != nil {
			invalid(c)
			return
		}
		v, e := s.CreateCategory(c.Request.Context(), in)
		reply(c, http.StatusCreated, v, e)
	})
	g.PATCH("/:id", func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			return
		}
		var in entity.CategoryInput
		if c.ShouldBindJSON(&in) != nil {
			invalid(c)
			return
		}
		v, e := s.UpdateCategory(c.Request.Context(), id, in)
		reply(c, 200, v, e)
	})
	g.DELETE("/:id", func(c *gin.Context) {
		id, ok := idParam(c)
		if !ok {
			return
		}
		reply(c, 204, nil, s.DeleteCategory(c.Request.Context(), id))
	})
}
