package media

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"strings"
	"testing"
	"time"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

type testPhotoRepository struct {
	Repository
	owner     entity.PhotoOwner
	createErr error
	onCreate  func()
}

func (r *testPhotoRepository) CreatePhoto(_ context.Context, _ string, _ int64, key string, _ int, _ bool, _ string) (entity.Photo, error) {
	if r.onCreate != nil {
		r.onCreate()
	}
	return entity.Photo{ID: 1, ObjectKey: key}, r.createErr
}

func (r *testPhotoRepository) GetPhotoOwner(context.Context, string, int64) (entity.PhotoOwner, error) {
	return r.owner, nil
}

type testStorage struct {
	Storage
	putKey, contentType, deletedKey, openedKey string
	cleanupErr                                 error
}

func (s *testStorage) Put(_ context.Context, key string, _ []byte, contentType string) error {
	s.putKey, s.contentType = key, contentType
	return nil
}

func (s *testStorage) Open(_ context.Context, key string) (io.ReadCloser, string, error) {
	s.openedKey = key
	return io.NopCloser(strings.NewReader("photo")), "image/png", nil
}

func (s *testStorage) Delete(ctx context.Context, key string) error {
	s.deletedKey, s.cleanupErr = key, ctx.Err()
	return s.cleanupErr
}

func TestUploadRejectsUnsupportedContent(t *testing.T) {
	storage := &testStorage{}
	service := New(&testPhotoRepository{}, storage, slog.Default())
	if _, err := service.Upload(t.Context(), "dishes", 123, []byte("<html>not a photo</html>"), 0, true, ""); !errors.Is(err, errs.ErrInvalid) || storage.putKey != "" {
		t.Fatalf("invalid upload reached storage: key=%q err=%v", storage.putKey, err)
	}
}

func TestUploadRemovesObjectWhenMetadataWriteFails(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	writeErr := errors.New("metadata write failed")
	repo := &testPhotoRepository{createErr: writeErr, onCreate: cancel}
	storage := &testStorage{}
	service := New(repo, storage, slog.Default())
	png := []byte{0x89, 'P', 'N', 'G', '\r', '\n', 0x1a, '\n'}
	_, err := service.Upload(ctx, "dishes", 123, png, 0, true, "")
	if !errors.Is(err, writeErr) || storage.putKey == "" || storage.contentType != "image/png" || storage.deletedKey != storage.putKey || storage.cleanupErr != nil {
		t.Fatalf("upload error=%v, wrote %q as %q, cleaned %q with error=%v", err, storage.putKey, storage.contentType, storage.deletedKey, storage.cleanupErr)
	}
}

func TestPhotoVisibilityFollowsDishStatus(t *testing.T) {
	stop := time.Now().Add(time.Hour)
	for _, tc := range []struct {
		name           string
		owner          entity.PhotoOwner
		admin, visible bool
	}{
		{"public sees active dish", entity.PhotoOwner{ObjectKey: "dish/active"}, false, true},
		{"public cannot see stopped dish", entity.PhotoOwner{ObjectKey: "dish/stopped", StoppedUntil: &stop}, false, false},
		{"public cannot see archived dish", entity.PhotoOwner{ObjectKey: "dish/archived", IsArchived: true}, false, false},
		{"admin can see stopped and archived dish", entity.PhotoOwner{ObjectKey: "dish/hidden", StoppedUntil: &stop, IsArchived: true}, true, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			storage := &testStorage{}
			service := New(&testPhotoRepository{owner: tc.owner}, storage, slog.Default())
			stream, contentType, err := service.Open(t.Context(), "dishes", 1, tc.admin)
			if stream != nil {
				defer stream.Close()
			}
			if tc.visible {
				if err != nil || stream == nil || contentType != "image/png" || storage.openedKey != tc.owner.ObjectKey {
					t.Fatalf("photo not returned: content type=%q key=%q err=%v", contentType, storage.openedKey, err)
				}
			} else if !errors.Is(err, errs.ErrNotFound) || storage.openedKey != "" || stream != nil {
				t.Fatalf("hidden photo reached storage: key=%q err=%v", storage.openedKey, err)
			}
		})
	}
}
