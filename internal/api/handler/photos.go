package handler

import (
	"io"
	"net/http"
	"strconv"

	"github.com/gin-gonic/gin"

	"project/internal/domain/entity"
)

func (h *Handler) uploadDishPhoto(c *gin.Context) { h.uploadPhoto(c, "dishes") }

func (h *Handler) uploadRestaurantPhoto(c *gin.Context) { h.uploadPhoto(c, "restaurant") }

func (h *Handler) publicPhoto(c *gin.Context) { h.openPhoto(c, false) }

func (h *Handler) getPhoto(c *gin.Context) { h.openPhoto(c, true) }

func (h *Handler) deletePhoto(c *gin.Context) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	if err := h.deps.Media.Delete(c.Request.Context(), c.Param("kind"), id); err != nil {
		h.respond(c, nil, err)
		return
	}
	c.Status(http.StatusNoContent)
}

func (h *Handler) uploadPhoto(c *gin.Context, kind string) {
	owner, ok := idParam(c)
	if !ok {
		return
	}
	upload, ok := readPhotoUpload(c)
	if !ok {
		return
	}
	p, err := h.deps.Media.Upload(c.Request.Context(), kind, owner, upload.data, upload.position, upload.primary, upload.caption)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	c.JSON(http.StatusCreated, toPhotoResponse(kind, p))
}

func (h *Handler) openPhoto(c *gin.Context, admin bool) {
	id, ok := idParam(c)
	if !ok {
		return
	}
	r, contentType, err := h.deps.Media.Open(c.Request.Context(), c.Param("kind"), id, admin)
	if err != nil {
		h.respond(c, nil, err)
		return
	}
	defer r.Close()
	c.Header("X-Content-Type-Options", "nosniff")
	c.Header("Content-Type", contentType)
	if _, err := io.Copy(c.Writer, r); err != nil {
		h.logger.ErrorContext(c.Request.Context(), "failed to stream photo", "error", err)
	}
}

func readPhotoUpload(c *gin.Context) (photoUpload, bool) {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, entity.MaxPhotoSize+(1<<20))
	file, header, err := c.Request.FormFile("file")
	if err != nil {
		invalid(c)
		return photoUpload{}, false
	}
	defer file.Close()
	if header.Size > entity.MaxPhotoSize {
		invalid(c)
		return photoUpload{}, false
	}
	data, err := io.ReadAll(io.LimitReader(file, entity.MaxPhotoSize+1))
	if err != nil {
		invalid(c)
		return photoUpload{}, false
	}
	position := 0
	if s := c.PostForm("position"); s != "" {
		position, err = strconv.Atoi(s)
		if err != nil {
			invalid(c)
			return photoUpload{}, false
		}
	}
	primary := false
	if s := c.PostForm("is_primary"); s != "" {
		primary, err = strconv.ParseBool(s)
		if err != nil {
			invalid(c)
			return photoUpload{}, false
		}
	}
	return photoUpload{data: data, position: position, primary: primary, caption: c.PostForm("caption")}, true
}
