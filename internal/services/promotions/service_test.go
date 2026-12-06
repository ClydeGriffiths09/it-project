package promotions

import (
	"context"
	"errors"
	"math"
	"testing"
	"time"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

type testRepository struct {
	Repository
	saved  entity.PromotionInput
	id     int64
	calls  int
	err    error
	filter entity.PromotionFilter
}

func (r *testRepository) SavePromotion(_ context.Context, id int64, in entity.PromotionInput) (entity.Promotion, error) {
	r.saved, r.id = in, id
	r.calls++
	return entity.Promotion{ID: id, Name: in.Name}, r.err
}

func (r *testRepository) ListPromotions(_ context.Context, f entity.PromotionFilter) ([]entity.Promotion, error) {
	r.filter = f
	r.calls++
	return []entity.Promotion{{ID: 1}}, r.err
}

func ptr[T any](v T) *T { return &v }

func TestSavePromotion(t *testing.T) {
	start := time.Date(2026, 12, 1, 0, 0, 0, 0, time.UTC)
	for _, tc := range []struct {
		name   string
		change func(*entity.PromotionInput)
		valid  bool
	}{
		{"selected dishes", func(*entity.PromotionInput) {}, true},
		{"all dishes", func(p *entity.PromotionInput) { p.AppliesToAll = ptr(true); p.DishIDs = nil }, true},
		{"disabled", func(p *entity.PromotionInput) { p.IsEnabled = ptr(false) }, true},
		{"blank name", func(p *entity.PromotionInput) { p.Name = "  " }, false},
		{"null byte", func(p *entity.PromotionInput) { p.Name = "A\x00" }, false},
		{"zero discount", func(p *entity.PromotionInput) { p.DiscountPercent = 0 }, false},
		{"negative discount", func(p *entity.PromotionInput) { p.DiscountPercent = -1 }, false},
		{"100 percent", func(p *entity.PromotionInput) { p.DiscountPercent = 100 }, false},
		{"precision", func(p *entity.PromotionInput) { p.DiscountPercent = 10.001 }, false},
		{"NaN", func(p *entity.PromotionInput) { p.DiscountPercent = math.NaN() }, false},
		{"infinity", func(p *entity.PromotionInput) { p.DiscountPercent = math.Inf(1) }, false},
		{"missing start", func(p *entity.PromotionInput) { p.StartsAt = time.Time{} }, false},
		{"missing end", func(p *entity.PromotionInput) { p.EndsAt = time.Time{} }, false},
		{"equal times", func(p *entity.PromotionInput) { p.EndsAt = p.StartsAt }, false},
		{"reversed times", func(p *entity.PromotionInput) { p.EndsAt = p.StartsAt.Add(-time.Hour) }, false},
		{"submicrosecond interval", func(p *entity.PromotionInput) { p.EndsAt = p.StartsAt.Add(time.Nanosecond) }, false},
		{"missing enabled", func(p *entity.PromotionInput) { p.IsEnabled = nil }, false},
		{"missing scope", func(p *entity.PromotionInput) { p.AppliesToAll = nil }, false},
		{"all with dish IDs", func(p *entity.PromotionInput) { p.AppliesToAll = ptr(true) }, false},
		{"selected empty", func(p *entity.PromotionInput) { p.DishIDs = []int64{} }, false},
		{"selected null", func(p *entity.PromotionInput) { p.DishIDs = nil }, false},
		{"duplicate IDs", func(p *entity.PromotionInput) { p.DishIDs = []int64{1, 1} }, false},
		{"invalid ID", func(p *entity.PromotionInput) { p.DishIDs = []int64{0} }, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &testRepository{}
			in := entity.PromotionInput{Name: " Sale ", DiscountPercent: 12.34, StartsAt: start, EndsAt: start.Add(time.Hour), IsEnabled: ptr(true), AppliesToAll: ptr(false), DishIDs: []int64{2, 1}}
			tc.change(&in)
			result, err := New(repo).SavePromotion(context.Background(), 7, in)
			if !tc.valid {
				if !errors.Is(err, errs.ErrInvalid) || repo.calls != 0 {
					t.Fatalf("err=%v calls=%d", err, repo.calls)
				}
				return
			}
			if err != nil || repo.calls != 1 || result.ID != 7 || repo.saved.Name != "Sale" || repo.saved.DishIDs == nil {
				t.Fatalf("result=%+v saved=%+v err=%v", result, repo.saved, err)
			}
		})
	}
	t.Run("repository error", func(t *testing.T) {
		repo := &testRepository{err: errs.ErrNotFound}
		_, err := New(repo).SavePromotion(context.Background(), 7, entity.PromotionInput{Name: "Sale", DiscountPercent: 10, StartsAt: start, EndsAt: start.Add(time.Hour), IsEnabled: ptr(true), AppliesToAll: ptr(true)})
		if !errors.Is(err, errs.ErrNotFound) || repo.calls != 1 {
			t.Fatalf("err=%v calls=%d", err, repo.calls)
		}
	})
}

func TestListPromotions(t *testing.T) {
	repo := &testRepository{}
	s := New(repo)
	for _, f := range []entity.PromotionFilter{{Page: 0, Limit: 1}, {Page: 1, Limit: 0}, {Page: 1, Limit: 1, Sort: "bad"}} {
		if _, err := s.ListPromotions(context.Background(), f); !errors.Is(err, errs.ErrInvalid) {
			t.Fatalf("filter=%+v err=%v", f, err)
		}
	}
	if repo.calls != 0 {
		t.Fatal("invalid filter reached repository")
	}
	page, err := s.ListPromotions(context.Background(), entity.PromotionFilter{Page: 2, Limit: 3, Search: " Sale ", Sort: "-discount_percent"})
	if err != nil || page.Page != 2 || page.Limit != 3 || len(page.Items) != 1 || repo.filter.Search != "Sale" || repo.calls != 1 {
		t.Fatalf("page=%+v filter=%+v err=%v", page, repo.filter, err)
	}
}
