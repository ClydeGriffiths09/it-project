package handler

import (
	"bytes"
	"encoding/json"
	"fmt"
	"log/slog"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
	"time"

	"project/internal/repository/postgres"
	"project/internal/services/admin"

	"github.com/gin-gonic/gin"
	"github.com/jmoiron/sqlx"
)

func TestCategoryAdminIntegration(t *testing.T) {
	dsn := os.Getenv("TEST_DATABASE_URL")
	if dsn == "" {
		t.Skip("TEST_DATABASE_URL is not set")
	}

	db, err := sqlx.Connect("postgres", dsn)
	if err != nil {
		t.Fatal(err)
	}
	defer db.Close()

	prefix := fmt.Sprintf("test_category_%d_", time.Now().UnixNano())

	var dishID int64

	defer func() {
		if dishID != 0 {
			if _, err := db.Exec(
				"DELETE FROM dishes WHERE id = $1", dishID,
			); err != nil {
				t.Errorf("dish cleanup: %v", err)
			}
		}

		if _, err := db.Exec(
			"DELETE FROM categories WHERE strpos(name, $1) = 1",
			prefix,
		); err != nil {
			t.Errorf("category cleanup: %v", err)
		}
	}()

	repo := postgres.NewCategoryRepository(db)
	service := admin.New(nil, nil, repo, time.Hour)

	gin.SetMode(gin.TestMode)

	h := New(nil, nil, nil, slog.Default(), time.Hour, false)
	router := gin.New()

	// Test-only middleware.
	auth := func(c *gin.Context) {
		c.Next()
	}

	h.RegisterCategoryAdmin(router, service, auth)

	base := "/api/v1/admin/categories"

	request := func(
		t *testing.T,
		method, path, body string,
		want int,
	) *httptest.ResponseRecorder {
		t.Helper()

		req := httptest.NewRequest(
			method,
			path,
			bytes.NewBufferString(body),
		)

		req.Header.Set("Content-Type", "application/json")

		w := httptest.NewRecorder()
		router.ServeHTTP(w, req)

		if w.Code != want {
			t.Fatalf(
				"%s %s: expected %d, got %d: %s",
				method,
				path,
				want,
				w.Code,
				w.Body.String(),
			)
		}

		return w
	}

	type category struct {
		ID       int64  `json:"id"`
		Name     string `json:"name"`
		Position int    `json:"position"`
	}

	decode := func(t *testing.T, w *httptest.ResponseRecorder) category {
		t.Helper()

		var result category
		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}
		return result
	}

	checkError := func(t *testing.T, w *httptest.ResponseRecorder, want string) {
		t.Helper()

		var result struct {
			Error struct {
				Code    string `json:"code"`
				Message string `json:"message"`
			} `json:"error"`
		}

		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if result.Error.Code != want || result.Error.Message == "" {
			t.Fatalf("unexpected error: %s", w.Body.String())
		}
	}

	var first, second category
	name := prefix + "Soups"

	if !t.Run("create", func(t *testing.T) {
		w := request(t, http.MethodPost, base,
			fmt.Sprintf(`{"name":%q,"position":1}`, name), 201)

		first = decode(t, w)

		if first.ID == 0 || first.Name != name || first.Position != 1 {
			t.Fatalf("unexpected category: %+v", first)
		}
	}) {
		t.FailNow()
	}

	path := fmt.Sprintf("%s/%d", base, first.ID)

	t.Run("get", func(t *testing.T) {
		got := decode(t, request(t, http.MethodGet, path, "", 200))
		if got != first {
			t.Fatalf("unexpected category: %+v", got)
		}
	})

	t.Run("duplicate_name", func(t *testing.T) {
		w := request(t, http.MethodPost, base,
			fmt.Sprintf(`{"name":%q}`, name), 409)

		checkError(t, w, "category_name_exists")
	})

	t.Run("update_name", func(t *testing.T) {
		newName := prefix + "Updated"

		got := decode(t, request(t, http.MethodPatch, path,
			fmt.Sprintf(`{"name":%q}`, newName), 200))

		if got.ID != first.ID || got.Name != newName || got.Position != 1 {
			t.Fatalf("unexpected category: %+v", got)
		}
	})

	t.Run("update_position", func(t *testing.T) {
		got := decode(t, request(t, http.MethodPatch, path,
			`{"position":5}`, 200))

		if got.ID != first.ID ||
			got.Name != prefix+"Updated" ||
			got.Position != 5 {
			t.Fatalf("unexpected category: %+v", got)
		}
	})

	if !t.Run("default_position", func(t *testing.T) {
		second = decode(t, request(t, http.MethodPost, base,
			fmt.Sprintf(`{"name":%q}`, prefix+"Salads"), 201))

		if second.ID == 0 || second.Position != 0 {
			t.Fatalf("unexpected category: %+v", second)
		}
	}) {
		t.FailNow()
	}

	t.Run("search_sort_pagination", func(t *testing.T) {
		for _, order := range []struct {
			sort string
			ids  []int64
		}{
			{"position", []int64{second.ID, first.ID}},
			{"-position", []int64{first.ID, second.ID}},
			{"name", []int64{second.ID, first.ID}},
			{"-name", []int64{first.ID, second.ID}},
		} {
			for i, expectedID := range order.ids {
				query := fmt.Sprintf(
					"%s?search=%s&sort=%s&page=%d&limit=1",
					base,
					strings.ToUpper(prefix),
					order.sort,
					i+1,
				)

				w := request(t, http.MethodGet, query, "", 200)

				var result struct {
					Items []category `json:"items"`
					Page  int        `json:"page"`
					Limit int        `json:"limit"`
				}

				if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
					t.Fatal(err)
				}

				if len(result.Items) != 1 ||
					result.Items[0].ID != expectedID ||
					result.Page != i+1 ||
					result.Limit != 1 {
					t.Fatalf("unexpected page: %+v", result)
				}
			}
		}
	})

	t.Run("empty_search_result", func(t *testing.T) {
		w := request(t, http.MethodGet,
			base+"?search="+prefix+"Nonexistent", "", 200)

		var result struct {
			Items []category `json:"items"`
		}

		if err := json.Unmarshal(w.Body.Bytes(), &result); err != nil {
			t.Fatal(err)
		}

		if result.Items == nil || len(result.Items) != 0 {
			t.Fatalf("expected empty array: %s", w.Body.String())
		}
	})

	t.Run("invalid_name", func(t *testing.T) {
		request(t, http.MethodPost, base, `{"name":"   "}`, 400)
	})

	t.Run("missing_name", func(t *testing.T) {
		request(t, http.MethodPost, base, `{"position":1}`, 400)
	})

	t.Run("invalid_position", func(t *testing.T) {
		request(t, http.MethodPatch, path, `{"position":-1}`, 400)
	})

	t.Run("empty_patch", func(t *testing.T) {
		request(t, http.MethodPatch, path, `{}`, 400)
	})

	t.Run("invalid_json", func(t *testing.T) {
		request(t, http.MethodPost, base, `{"name":`, 400)
	})

	t.Run("invalid_sort", func(t *testing.T) {
		request(t, http.MethodGet, base+"?sort=unknown", "", 400)
	})

	t.Run("invalid_pagination", func(t *testing.T) {
		request(t, http.MethodGet, base+"?page=0", "", 400)
		request(t, http.MethodGet, base+"?limit=101", "", 400)
		request(t, http.MethodGet, base+"?page=abc", "", 400)
	})

	t.Run("delete_category_with_dish", func(t *testing.T) {
		err := db.Get(&dishID, `
			INSERT INTO dishes
				(category_id, name, portion_weight, price)
			VALUES ($1, $2, 200, 300)
			RETURNING id
		`, first.ID, prefix+"Dish")

		if err != nil {
			t.Fatal(err)
		}

		w := request(t, http.MethodDelete, path, "", 409)
		checkError(t, w, "category_in_use")

		var categoryExists, dishExists bool

		err = db.Get(&categoryExists,
			"SELECT EXISTS(SELECT 1 FROM categories WHERE id=$1)",
			first.ID)
		if err != nil {
			t.Fatal(err)
		}

		err = db.Get(&dishExists,
			"SELECT EXISTS(SELECT 1 FROM dishes WHERE id=$1)",
			dishID)
		if err != nil {
			t.Fatal(err)
		}

		if !categoryExists || !dishExists {
			t.Fatal("category or dish was unexpectedly deleted")
		}

		if _, err := db.Exec(
			"DELETE FROM dishes WHERE id=$1", dishID,
		); err != nil {
			t.Fatal(err)
		}

		dishID = 0
	})

	t.Run("delete_empty_category", func(t *testing.T) {
		request(t, http.MethodDelete, path, "", 204)

		var exists bool
		err := db.Get(&exists,
			"SELECT EXISTS(SELECT 1 FROM categories WHERE id=$1)",
			first.ID)

		if err != nil {
			t.Fatal(err)
		}

		if exists {
			t.Fatal("category was not deleted from database")
		}
	})

	t.Run("get_deleted", func(t *testing.T) {
		request(t, http.MethodGet, path, "", 404)
	})

	t.Run("update_nonexistent", func(t *testing.T) {
		request(t, http.MethodPatch, path, `{"position":3}`, 404)
	})

	t.Run("delete_nonexistent", func(t *testing.T) {
		request(t, http.MethodDelete, path, "", 404)
	})
}
