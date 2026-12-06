package media

import (
	"context"
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"io"
	"math"
	"net/http"
	"time"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
	"project/internal/services/dishrules"
)

func (s *Service) Upload(ctx context.Context, kind string, owner int64, data []byte, position int, primary bool, caption string) (entity.Photo, error) {
	if (kind != "dishes" && kind != "restaurant") || len(data) == 0 || len(data) > entity.MaxPhotoSize || position < 0 || position > math.MaxInt32 {
		return entity.Photo{}, fmt.Errorf("media.Upload.validate: %w", errs.ErrInvalid)
	}
	contentType := http.DetectContentType(data)
	if contentType != "image/jpeg" && contentType != "image/png" && contentType != "image/webp" {
		return entity.Photo{}, fmt.Errorf("media.Upload.contentType: %w", errs.ErrInvalid)
	}
	var id [16]byte
	if _, err := rand.Read(id[:]); err != nil {
		return entity.Photo{}, fmt.Errorf("media.Upload.random: %w", err)
	}
	key := kind + "/" + hex.EncodeToString(id[:])
	if err := s.storage.Put(ctx, key, data, contentType); err != nil {
		return entity.Photo{}, fmt.Errorf("media.Upload.store: %w", err)
	}
	photo, err := s.repo.CreatePhoto(ctx, kind, owner, key, position, primary, caption)
	if err != nil {
		cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 5*time.Second)
		defer cancel()
		if cleanup := s.storage.Delete(cleanupCtx, key); cleanup != nil {
			s.logger.Error("failed to clean uploaded photo", "key", key, "error", cleanup)
		}
		return entity.Photo{}, fmt.Errorf("media.Upload.save: %w", err)
	}
	return photo, nil
}

func (s *Service) Open(ctx context.Context, kind string, id int64, admin bool) (io.ReadCloser, string, error) {
	owner, err := s.repo.GetPhotoOwner(ctx, kind, id)
	if err != nil {
		return nil, "", fmt.Errorf("media.Open.find: %w", err)
	}
	if !admin && !dishrules.Visible(entity.Dish{IsArchived: &owner.IsArchived, StoppedUntil: owner.StoppedUntil}, time.Now()) {
		return nil, "", fmt.Errorf("media.Open.visibility: %w", errs.ErrNotFound)
	}
	r, t, err := s.storage.Open(ctx, owner.ObjectKey)
	if err != nil {
		return nil, "", fmt.Errorf("media.Open.read: %w", err)
	}
	return r, t, nil
}

func (s *Service) Delete(ctx context.Context, kind string, id int64) error {
	key, err := s.repo.DeletePhoto(ctx, kind, id)
	if err != nil {
		return fmt.Errorf("media.Delete.deleteRecord: %w", err)
	}
	s.Cleanup(ctx, []string{key})
	return nil
}

func (s *Service) Cleanup(ctx context.Context, keys []string) {
	cleanupCtx, cancel := context.WithTimeout(context.WithoutCancel(ctx), 10*time.Second)
	defer cancel()
	for _, key := range keys {
		if err := s.storage.Delete(cleanupCtx, key); err != nil {
			s.logger.Error("failed to delete photo from storage", "key", key, "error", err)
		}
	}
}
