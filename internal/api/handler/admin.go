package handler

import (
	"net/http"
	"time"

	"github.com/gin-gonic/gin"

	"project/internal/domain/entity"
)

const adminCookiePath = "/api/v1/admin"

func (h *Handler) login(c *gin.Context) {
	var request loginRequest
	if err := c.ShouldBindJSON(&request); err != nil {
		invalid(c)
		return
	}
	token, err := h.admin.Login(c.Request.Context(), request.Login, request.Password)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: token, Path: adminCookiePath,
		MaxAge: int((h.sessionTTL + time.Second - 1) / time.Second), Expires: time.Now().Add(h.sessionTTL),
		HttpOnly: true, Secure: h.cookieSecure, SameSite: http.SameSiteLaxMode,
	})
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	value, _ := c.Get(adminContextKey)
	admin := value.(entity.Admin)
	c.JSON(http.StatusOK, admin)
}

func (h *Handler) logout(c *gin.Context) {
	value, _ := c.Get(sessionContextKey)
	if err := h.admin.Logout(c.Request.Context(), value.(string)); err != nil {
		h.respond(c, nil, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Path: adminCookiePath, MaxAge: -1,
		HttpOnly: true, Secure: h.cookieSecure, SameSite: http.SameSiteLaxMode,
	})
	c.Status(http.StatusNoContent)
}
