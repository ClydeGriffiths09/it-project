package dishrules

import (
	"slices"
	"testing"
	"time"

	"project/internal/domain/entity"
)

func pointer[T any](value T) *T { return &value }

func TestPrice(t *testing.T) {
	now := time.Date(2026, 12, 6, 12, 0, 0, 0, time.UTC)
	promotion := func(id int64, percent float64, enabled bool, from, until time.Time) entity.Promotion {
		return entity.Promotion{ID: id, DiscountPercent: percent, IsEnabled: enabled, StartsAt: from, EndsAt: until}
	}

	for _, tc := range []struct {
		name        string
		price, want float64
		promotions  []entity.Promotion
		activeIDs   []int64
	}{
		{name: "base price", price: 99.99, want: 99.99},
		{
			name: "sequential discounts with inclusive start and exclusive end", price: 100, want: 72,
			promotions: []entity.Promotion{
				promotion(1, 10, true, now, now.Add(time.Hour)),
				promotion(2, 20, true, now.Add(-time.Hour), now.Add(time.Hour)),
				promotion(3, 90, false, now.Add(-time.Hour), now.Add(time.Hour)),
				promotion(4, 90, true, now.Add(-time.Hour), now),
				promotion(5, 90, true, now.Add(time.Nanosecond), now.Add(time.Hour)),
			},
			activeIDs: []int64{1, 2},
		},
		{
			name: "round once after all discounts", price: .05, want: .04,
			promotions: []entity.Promotion{
				promotion(1, 10, true, now, now.Add(time.Hour)),
				promotion(2, 10, true, now, now.Add(time.Hour)),
			},
			activeIDs: []int64{1, 2},
		},
		{
			name: "half cent rounds up", price: .05, want: .05,
			promotions: []entity.Promotion{promotion(1, 10, true, now, now.Add(time.Hour))},
			activeIDs:  []int64{1},
		},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := entity.Dish{Price: &tc.price, Promotions: tc.promotions}
			Price(&d, now)
			if d.FinalPrice != tc.want {
				t.Fatalf("final price = %v, want %v", d.FinalPrice, tc.want)
			}
			var ids []int64
			for _, active := range d.Promotions {
				ids = append(ids, active.ID)
			}
			if !slices.Equal(ids, tc.activeIDs) {
				t.Fatalf("active promotions = %v, want %v", ids, tc.activeIDs)
			}
		})
	}
}

func TestNutrition(t *testing.T) {
	ingredients := []entity.DishIngredient{
		{Weight: 50, Calories: 101, Protein: 12, Fat: 4, Carbohydrates: 6},
		{Weight: 25, Calories: 71, Protein: 8, Fat: 16, Carbohydrates: 20},
	}
	saved := entity.Nutrition{Calories: pointer(220.0), Protein: pointer(9.0), Fat: pointer(5.0), Carbohydrates: pointer(30.0)}
	for _, tc := range []struct {
		name     string
		dish     entity.Dish
		want     [4]float64
		hasSaved bool
	}{
		{"automatic with retained manual values", entity.Dish{Ingredients: &ingredients, Nutrition: &saved}, [4]float64{68.25, 8, 6, 8}, true},
		{"automatic without ingredients", entity.Dish{Ingredients: &[]entity.DishIngredient{}}, [4]float64{}, false},
		{"round totals after summing", entity.Dish{Ingredients: &[]entity.DishIngredient{{Weight: .5, Calories: 1}, {Weight: .5, Calories: 1}}}, [4]float64{.01}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			d := tc.dish
			Nutrition(&d)
			if d.Nutrition == nil || d.Nutrition.IsManual {
				t.Fatalf("expected automatic nutrition, got %+v", d.Nutrition)
			}
			for i, value := range [...]*float64{d.Nutrition.Calories, d.Nutrition.Protein, d.Nutrition.Fat, d.Nutrition.Carbohydrates} {
				if value == nil || *value != tc.want[i] {
					t.Fatalf("nutrition field %d = %v, want %v", i, value, tc.want[i])
				}
			}
			if (d.ManualNutrition != nil) != tc.hasSaved || tc.hasSaved && (!d.ManualNutrition.IsManual || *d.ManualNutrition.Calories != 220) {
				t.Fatalf("unexpected retained manual values: %+v", d.ManualNutrition)
			}
		})
	}
	t.Run("manual takes precedence", func(t *testing.T) {
		manual := saved
		manual.IsManual = true
		d := entity.Dish{Ingredients: &ingredients, Nutrition: &manual}
		Nutrition(&d)
		if d.Nutrition != &manual || d.ManualNutrition == nil || *d.ManualNutrition.Calories != 220 {
			t.Fatalf("manual values changed: %+v", d)
		}
	})
}

func TestVisibleAtStopBoundary(t *testing.T) {
	now := time.Date(2026, 12, 6, 21, 0, 0, 0, time.UTC)
	if !Visible(entity.Dish{StoppedUntil: &now}, now) {
		t.Fatal("dish must become visible at its stop deadline")
	}
	future := now.Add(time.Nanosecond)
	if Visible(entity.Dish{StoppedUntil: &future}, now) {
		t.Fatal("dish is still stopped")
	}
	if Visible(entity.Dish{StoppedUntil: &now, IsArchived: pointer(true)}, now) {
		t.Fatal("archived dish must stay hidden even after the stop expires")
	}
}
