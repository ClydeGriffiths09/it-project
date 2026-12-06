package menu

import (
	"context"
	"errors"
	"io"
	"log/slog"
	"slices"
	"testing"
	"time"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

type testRepository struct {
	Repository
	dishes    []entity.Dish
	dish      entity.Dish
	views     []int64
	viewErr   error
	relations []int64
}

func (r *testRepository) ListDishes(context.Context, int64, string) ([]entity.Dish, error) {
	return slices.Clone(r.dishes), nil
}
func (r *testRepository) GetDish(context.Context, int64) (entity.Dish, error)     { return r.dish, nil }
func (r *testRepository) LoadDishPromotions(context.Context, []entity.Dish) error { return nil }
func (r *testRepository) LoadDishRelations(_ context.Context, dishes []entity.Dish, _ bool) error {
	for _, d := range dishes {
		r.relations = append(r.relations, d.ID)
	}
	return nil
}
func (r *testRepository) CreateDishView(_ context.Context, id int64) error {
	r.views = append(r.views, id)
	return r.viewErr
}

func TestMenuSortsByFinalPriceAfterFiltering(t *testing.T) {
	now := time.Now()
	price, cheaper := 100.0, 60.0
	stop := now.Add(time.Hour)
	archived := true
	repo := &testRepository{dishes: []entity.Dish{
		{ID: 1, Price: &price, Promotions: []entity.Promotion{{IsEnabled: true, DiscountPercent: 50, StartsAt: now.Add(-time.Hour), EndsAt: now.Add(time.Hour)}}},
		{ID: 2, Price: &cheaper},
		{ID: 3, Price: &cheaper, StoppedUntil: &stop},
		{ID: 4, Price: &cheaper, IsArchived: &archived},
	}}
	service := New(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	page, err := service.Dishes(t.Context(), entity.DishFilter{Page: 1, Limit: 1, Sort: "price"})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != 1 || page.Items[0].FinalPrice != 50 {
		t.Fatalf("first page = %+v, error = %v", page, err)
	}
	page, err = service.Dishes(t.Context(), entity.DishFilter{Page: 2, Limit: 1, Sort: "price"})
	if err != nil || len(page.Items) != 1 || page.Items[0].ID != 2 || page.Items[0].FinalPrice != 60 {
		t.Fatalf("second page = %+v, error = %v", page, err)
	}
	page, err = service.Dishes(t.Context(), entity.DishFilter{Page: 3, Limit: 1, Sort: "price"})
	if err != nil || page.Items == nil || len(page.Items) != 0 || !slices.Equal(repo.relations, []int64{1, 2}) {
		t.Fatalf("last page = %+v, loaded details = %v, error = %v", page, repo.relations, err)
	}
}

func TestMenuCountsOnlyVisibleDishViews(t *testing.T) {
	stoppedUntil := time.Now().Add(time.Hour)
	repo := &testRepository{dish: entity.Dish{ID: 7, StoppedUntil: &stoppedUntil}, viewErr: errors.New("view storage unavailable")}
	service := New(repo, slog.New(slog.NewTextHandler(io.Discard, nil)))
	if _, err := service.Dish(t.Context(), 7); !errors.Is(err, errs.ErrNotFound) || len(repo.views) != 0 || len(repo.relations) != 0 {
		t.Fatalf("hidden dish returned or viewed: views=%v details=%v err=%v", repo.views, repo.relations, err)
	}
	repo.dish.StoppedUntil = nil
	d, err := service.Dish(t.Context(), 7)
	if err != nil || d.ID != 7 || !slices.Equal(repo.views, []int64{7}) {
		t.Fatalf("a view write failure must not block a visible dish: dish=%+v views=%v err=%v", d, repo.views, err)
	}
}
