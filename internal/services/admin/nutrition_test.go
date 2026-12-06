package admin

import (
	"context"
	"errors"
	"math"
	"testing"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func TestValidateDishNutrition(t *testing.T) {
	ptr := func(v float64) *float64 { return &v }
	manual := func() *entity.Nutrition {
		return &entity.Nutrition{IsManual: true, Calories: ptr(120.25), Protein: ptr(0), Fat: ptr(5.5), Carbohydrates: ptr(20)}
	}
	for _, tc := range []struct {
		name    string
		input   func() *entity.Nutrition
		invalid bool
	}{
		{"omitted", func() *entity.Nutrition { return nil }, false},
		{"automatic", func() *entity.Nutrition { return &entity.Nutrition{} }, false},
		{"manual", manual, false},
		{"all_zero", func() *entity.Nutrition {
			return &entity.Nutrition{IsManual: true, Calories: ptr(0), Protein: ptr(0), Fat: ptr(0), Carbohydrates: ptr(0)}
		}, false},
		{"missing_calories", func() *entity.Nutrition { n := manual(); n.Calories = nil; return n }, true},
		{"missing_protein", func() *entity.Nutrition { n := manual(); n.Protein = nil; return n }, true},
		{"missing_fat", func() *entity.Nutrition { n := manual(); n.Fat = nil; return n }, true},
		{"missing_carbs", func() *entity.Nutrition { n := manual(); n.Carbohydrates = nil; return n }, true},
		{"negative", func() *entity.Nutrition { n := manual(); n.Fat = ptr(-0.01); return n }, true},
		{"nan", func() *entity.Nutrition { n := manual(); n.Protein = ptr(math.NaN()); return n }, true},
		{"infinity", func() *entity.Nutrition { n := manual(); n.Protein = ptr(math.Inf(1)); return n }, true},
		{"precision", func() *entity.Nutrition { n := manual(); n.Calories = ptr(1.001); return n }, true},
		{"overflow", func() *entity.Nutrition { n := manual(); n.Calories = ptr(100_000_000); return n }, true},
		{"maximum", func() *entity.Nutrition { n := manual(); n.Calories = ptr(99_999_999.99); return n }, false},
		{"automatic_with_value", func() *entity.Nutrition { return &entity.Nutrition{Calories: ptr(0)} }, true},
	} {
		t.Run(tc.name, func(t *testing.T) {
			err := validateDishNutrition(tc.input())
			if tc.invalid && !errors.Is(err, errs.ErrInvalid) || !tc.invalid && err != nil {
				t.Fatalf("unexpected error: %v", err)
			}
		})
	}
}

type nutritionTestRepository struct {
	DishRepository
	calls int
	last  entity.Dish
}

func (r *nutritionTestRepository) SaveDish(_ context.Context, _, id int64, d entity.Dish) (int64, error) {
	r.calls++
	r.last = d
	return id, nil
}

func TestSaveDishNutritionValidation(t *testing.T) {
	repo := &nutritionTestRepository{}
	svc := &Service{dishes: repo}
	if _, err := svc.SaveDish(context.Background(), 1, 2, entity.Dish{Nutrition: &entity.Nutrition{IsManual: true}}); !errors.Is(err, errs.ErrInvalid) || repo.calls != 0 {
		t.Fatalf("invalid request reached repository: %v, %d calls", err, repo.calls)
	}
	n := &entity.Nutrition{IsManual: false}
	if id, err := svc.SaveDish(context.Background(), 1, 2, entity.Dish{Nutrition: n}); err != nil || id != 2 || repo.calls != 1 || repo.last.Nutrition != n {
		t.Fatalf("valid request did not reach repository: %d %v", id, err)
	}
	if _, err := svc.SaveDish(context.Background(), 1, 2, entity.Dish{}); err != nil || repo.calls != 2 || repo.last.Nutrition != nil {
		t.Fatalf("omitted nutrition changed: %v", err)
	}
}
