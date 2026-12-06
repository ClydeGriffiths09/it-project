package showcase

import (
	"cmp"
	"context"
	"fmt"
	"slices"
	"time"

	"project/internal/domain/entity"
	"project/internal/services/dishrules"
)

func (s *Service) Restaurant(ctx context.Context) (entity.Restaurant, error) {
	restaurant, err := s.repo.GetRestaurant(ctx)
	if err != nil {
		return entity.Restaurant{}, fmt.Errorf("showcase.Restaurant.get: %w", err)
	}
	return restaurant, nil
}

func (s *Service) Home(ctx context.Context) (entity.Home, error) {
	restaurant, err := s.Restaurant(ctx)
	if err != nil {
		return entity.Home{}, fmt.Errorf("showcase.Home.restaurant: %w", err)
	}
	var now time.Time
	var dishes []entity.Dish
	var selectedID int64
	if err := s.repo.WithDishDayLock(ctx, func(ctx context.Context) error {
		now = time.Now()
		var err error
		dishes, err = s.repo.ListDishes(ctx, 0, "")
		if err != nil {
			return fmt.Errorf("showcase.Home.dishes: %w", err)
		}
		dishes = slices.DeleteFunc(dishes, func(d entity.Dish) bool { return !dishrules.Visible(d, now) })
		selectedID, err = s.selectDishDay(ctx, dishes, now)
		return err
	}); err != nil {
		return entity.Home{}, fmt.Errorf("showcase.Home.selection: %w", err)
	}

	home := entity.Home{Restaurant: restaurant, SignatureDishes: []entity.Dish{}, NewDishes: []entity.Dish{}}
	cutoff := monthsBefore(now.In(dishrules.MoscowDay(now).Location()), 3)
	for _, d := range dishes {
		switch {
		case d.ID == selectedID:
			home.DishOfDay = &d
		case d.SignatureSince != nil:
			home.SignatureDishes = append(home.SignatureDishes, d)
		case d.CreatedAt != nil && d.CreatedAt.After(cutoff):
			home.NewDishes = append(home.NewDishes, d)
		}
	}
	slices.SortFunc(home.SignatureDishes, func(a, b entity.Dish) int {
		return cmp.Or(a.SignatureSince.Compare(*b.SignatureSince), cmp.Compare(a.ID, b.ID))
	})
	slices.SortFunc(home.NewDishes, func(a, b entity.Dish) int {
		return cmp.Or(b.CreatedAt.Compare(*a.CreatedAt), cmp.Compare(a.ID, b.ID))
	})

	items := append(slices.Clone(home.SignatureDishes), home.NewDishes...)
	if err := s.repo.LoadDishPromotions(ctx, items); err != nil {
		return entity.Home{}, fmt.Errorf("showcase.Home.promotions: %w", err)
	}
	if err := s.repo.LoadDishRelations(ctx, items, false); err != nil {
		return entity.Home{}, fmt.Errorf("showcase.Home.photos: %w", err)
	}
	for i := range items {
		dishrules.Price(&items[i], now)
		dishrules.Public(&items[i])
	}
	copy(home.SignatureDishes, items)
	copy(home.NewDishes, items[len(home.SignatureDishes):])
	if home.DishOfDay != nil {
		day := []entity.Dish{*home.DishOfDay}
		if err := s.repo.LoadDishPromotions(ctx, day); err != nil {
			return entity.Home{}, fmt.Errorf("showcase.Home.dayPromotions: %w", err)
		}
		if err := s.repo.LoadDishRelations(ctx, day, true); err != nil {
			return entity.Home{}, fmt.Errorf("showcase.Home.dayDetails: %w", err)
		}
		dishrules.Price(&day[0], now)
		dishrules.Nutrition(&day[0])
		dishrules.Public(&day[0])
		home.DishOfDay = &day[0]
	}
	return home, nil
}

func (s *Service) selectDishDay(ctx context.Context, dishes []entity.Dish, now time.Time) (int64, error) {
	start := dishrules.MoscowDay(now)
	current, err := s.repo.GetDishDay(ctx)
	if err != nil {
		return 0, fmt.Errorf("showcase.selectDishDay.current: %w", err)
	}
	stats, err := s.repo.ListDishViewStats(ctx, start, now)
	if err != nil {
		return 0, fmt.Errorf("showcase.selectDishDay.views: %w", err)
	}
	visible := make(map[int64]bool, len(dishes))
	for _, d := range dishes {
		visible[d.ID] = true
	}
	var first time.Time
	var best entity.DishViewStats
	for _, row := range stats {
		if first.IsZero() || row.FirstView.Before(first) {
			first = row.FirstView
		}
		if visible[row.DishID] && cmp.Or(cmp.Compare(row.Count, best.Count), row.LastView.Compare(best.LastView), cmp.Compare(row.LastID, best.LastID), cmp.Compare(best.DishID, row.DishID)) > 0 {
			best = row
		}
	}
	if first.IsZero() || now.Before(first.Add(time.Hour)) || best.DishID == 0 {
		if current != nil {
			if err := s.repo.DeleteDishDay(ctx); err != nil {
				return 0, fmt.Errorf("showcase.selectDishDay.clear: %w", err)
			}
		}
		return 0, nil
	}
	if current != nil && !current.SelectedAt.Before(start) && visible[current.DishID] &&
		(now.Before(current.SelectedAt.Add(time.Hour)) || current.DishID == best.DishID) {
		return current.DishID, nil
	}
	if err := s.repo.UpsertDishDay(ctx, entity.DishDaySelection{DishID: best.DishID, SelectedAt: now}); err != nil {
		return 0, fmt.Errorf("showcase.selectDishDay.save: %w", err)
	}
	return best.DishID, nil
}

func monthsBefore(now time.Time, months int) time.Time {
	first := time.Date(now.Year(), now.Month()-time.Month(months), 1, now.Hour(), now.Minute(), now.Second(), now.Nanosecond(), now.Location())
	day := min(now.Day(), first.AddDate(0, 1, -1).Day())
	return first.AddDate(0, 0, day-1)
}
