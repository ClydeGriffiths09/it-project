package admin

import (
	"context"
	"crypto/rand"
	"encoding/base64"
	"errors"
	"fmt"
	"strings"

	"golang.org/x/crypto/bcrypt"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func validateCategory(in *entity.CategoryInput, create bool) error {
	if in.Name == nil && (create || in.Position == nil) {
		return errs.ErrInvalid
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		if name == "" || strings.ContainsRune(name, 0) {
			return errs.ErrInvalid
		}
		in.Name = &name
	}
	if in.Position != nil && (*in.Position < 0 || int64(*in.Position) > 2147483647) {
		return errs.ErrInvalid
	}
	return nil
}

func (s *Service) Categories(ctx context.Context, f entity.CategoryFilter) (entity.CategoryPage, error) {
	if f.Page < 1 || f.Page > 1000000 || f.Limit < 1 || f.Limit > 100 {
		return entity.CategoryPage{}, errs.ErrInvalid
	}
	switch f.Sort {
	case "", "name", "-name", "position", "-position":
	default:
		return entity.CategoryPage{}, errs.ErrInvalid
	}
	if strings.ContainsRune(f.Search, 0) {
		return entity.CategoryPage{}, errs.ErrInvalid
	}
	items, err := s.categories.Categories(ctx, f)
	return entity.CategoryPage{Items: items, Page: f.Page, Limit: f.Limit}, err
}

func (s *Service) Category(ctx context.Context, id int64) (entity.Category, error) {
	return s.categories.Category(ctx, id)
}

func (s *Service) CreateCategory(ctx context.Context, in entity.CategoryInput) (entity.Category, error) {
	if err := validateCategory(&in, true); err != nil {
		return entity.Category{}, err
	}
	return s.categories.CreateCategory(ctx, in)
}

func (s *Service) UpdateCategory(ctx context.Context, id int64, in entity.CategoryInput) (entity.Category, error) {
	if err := validateCategory(&in, false); err != nil {
		return entity.Category{}, err
	}
	return s.categories.UpdateCategory(ctx, id, in)
}

func (s *Service) DeleteCategory(ctx context.Context, id int64) error {
	return s.categories.DeleteCategory(ctx, id)
}

func (s *Service) Login(ctx context.Context, login, password string) (string, error) {
	admin, err := s.admins.ByLogin(ctx, login)
	if errors.Is(err, errs.ErrNotFound) {
		return "", fmt.Errorf("admin.Login.credentials: %w", errs.ErrUnauthorized)
	}
	if err != nil {
		return "", fmt.Errorf("admin.Login.findAdmin: %w", err)
	}
	if !admin.IsActive || bcrypt.CompareHashAndPassword([]byte(admin.PasswordHash), []byte(password)) != nil {
		return "", fmt.Errorf("admin.Login.credentials: %w", errs.ErrUnauthorized)
	}
	raw := make([]byte, 32)
	if _, err := rand.Read(raw); err != nil {
		return "", fmt.Errorf("admin.Login.generateSession: %w", err)
	}
	token := base64.RawURLEncoding.EncodeToString(raw)
	if err := s.sessions.Create(ctx, token, admin.ID, s.ttl); err != nil {
		return "", fmt.Errorf("admin.Login.createSession: %w", err)
	}
	return token, nil
}

func (s *Service) Authenticate(ctx context.Context, token string) (entity.Admin, error) {
	raw, err := base64.RawURLEncoding.DecodeString(token)
	if err != nil || len(raw) != 32 {
		return entity.Admin{}, fmt.Errorf("admin.Authenticate.session: %w", errs.ErrUnauthorized)
	}
	id, err := s.sessions.AdminID(ctx, token)
	if errors.Is(err, errs.ErrNotFound) {
		return entity.Admin{}, fmt.Errorf("admin.Authenticate.session: %w", errs.ErrUnauthorized)
	}
	if err != nil {
		return entity.Admin{}, fmt.Errorf("admin.Authenticate.getSession: %w", err)
	}
	admin, err := s.admins.ByID(ctx, id)
	if errors.Is(err, errs.ErrNotFound) || (err == nil && !admin.IsActive) {
		return entity.Admin{}, fmt.Errorf("admin.Authenticate.admin: %w", errs.ErrUnauthorized)
	}
	if err != nil {
		return entity.Admin{}, fmt.Errorf("admin.Authenticate.getAdmin: %w", err)
	}
	return admin, nil
}

func (s *Service) Logout(ctx context.Context, token string) error {
	if err := s.sessions.Delete(ctx, token); err != nil {
		return fmt.Errorf("admin.Logout.deleteSession: %w", err)
	}
	return nil
}
