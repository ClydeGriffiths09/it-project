package auth

import (
	"context"
	"errors"
	"testing"
	"time"

	"golang.org/x/crypto/bcrypt"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

type testAdminRepo struct {
	admin entity.Admin
}

func (r *testAdminRepo) GetAdminByLogin(_ context.Context, login string) (entity.Admin, error) {
	if r.admin.Login != login {
		return entity.Admin{}, errs.ErrNotFound
	}
	return r.admin, nil
}
func (r *testAdminRepo) GetAdminByID(_ context.Context, id int64) (entity.Admin, error) {
	if r.admin.ID != id {
		return entity.Admin{}, errs.ErrNotFound
	}
	return r.admin, nil
}

type testSessions struct {
	token   string
	adminID int64
	ttl     time.Duration
}

func (r *testSessions) Create(_ context.Context, token string, id int64, ttl time.Duration) error {
	r.token, r.adminID, r.ttl = token, id, ttl
	return nil
}
func (r *testSessions) GetAdminID(_ context.Context, token string) (int64, error) {
	if r.token == "" || token != r.token {
		return 0, errs.ErrNotFound
	}
	return r.adminID, nil
}
func (r *testSessions) Delete(_ context.Context, token string) error {
	if token == r.token {
		r.token = ""
	}
	return nil
}

func TestAdminSessionLifecycle(t *testing.T) {
	hash, err := bcrypt.GenerateFromPassword([]byte("test password"), bcrypt.MinCost)
	if err != nil {
		t.Fatal(err)
	}
	admins := &testAdminRepo{admin: entity.Admin{ID: 8, Login: "admin", PasswordHash: string(hash), IsActive: true}}
	sessions := &testSessions{}
	service := New(admins, sessions, time.Hour)
	for _, credentials := range [][2]string{{"missing", "test password"}, {"admin", "incorrect"}} {
		if _, err := service.Login(t.Context(), credentials[0], credentials[1]); !errors.Is(err, errs.ErrUnauthorized) || sessions.token != "" {
			t.Fatalf("a session was issued for invalid credentials: %v", err)
		}
	}
	if _, err := service.Authenticate(t.Context(), "invalid token"); !errors.Is(err, errs.ErrUnauthorized) {
		t.Fatalf("malformed session accepted: %v", err)
	}
	token, err := service.Login(t.Context(), "admin", "test password")
	if err != nil || token == "" || sessions.token != token || sessions.ttl != time.Hour {
		t.Fatalf("login did not store the session with its TTL: ttl=%v err=%v", sessions.ttl, err)
	}
	if admin, err := service.Authenticate(t.Context(), token); err != nil || admin.ID != admins.admin.ID {
		t.Fatalf("valid session rejected: %+v %v", admin, err)
	}
	admins.admin.IsActive = false
	if _, err := service.Authenticate(t.Context(), token); !errors.Is(err, errs.ErrUnauthorized) {
		t.Fatalf("inactive administrator kept access: %v", err)
	}
	if _, err := service.Login(t.Context(), "admin", "test password"); !errors.Is(err, errs.ErrUnauthorized) || sessions.token != token {
		t.Fatalf("inactive administrator could sign in: %v", err)
	}
	admins.admin.IsActive = true
	if err := service.Logout(t.Context(), token); err != nil {
		t.Fatal(err)
	}
	if _, err := service.Authenticate(t.Context(), token); !errors.Is(err, errs.ErrUnauthorized) {
		t.Fatalf("revoked session kept access: %v", err)
	}
}
