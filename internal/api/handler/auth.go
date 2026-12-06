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
	if !bindJSON(c, &request) {
		return
	}
	token, err := h.deps.Admin.Login(c.Request.Context(), request.Login, request.Password)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Value: token, Path: adminCookiePath,
		MaxAge: int((h.config.SessionTTL + time.Second - 1) / time.Second), Expires: time.Now().Add(h.config.SessionTTL),
		HttpOnly: true, Secure: h.config.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	c.Status(http.StatusNoContent)
}

func (h *Handler) me(c *gin.Context) {
	value, _ := c.Get(adminContextKey)
	admin := value.(entity.Admin)
	c.JSON(http.StatusOK, toAdminResponse(admin))
}

func (h *Handler) logout(c *gin.Context) {
	value, _ := c.Get(sessionContextKey)
	if err := h.deps.Admin.Logout(c.Request.Context(), value.(string)); err != nil {
		h.respond(c, nil, err)
		return
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name: sessionCookie, Path: adminCookiePath, MaxAge: -1,
		HttpOnly: true, Secure: h.config.CookieSecure, SameSite: http.SameSiteLaxMode,
	})
	c.Status(http.StatusNoContent)
}
