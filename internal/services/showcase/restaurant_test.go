package showcase

import (
	"context"
	"errors"
	"testing"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

type restaurantTestRepository struct {
	Repository
	input entity.RestaurantInput
	calls int
	err   error
}

func (r *restaurantTestRepository) SaveRestaurant(_ context.Context, in entity.RestaurantInput) (int64, bool, error) {
	r.calls++
	r.input = in
	return 1, true, r.err
}

func TestSaveRestaurant(t *testing.T) {
	valid := func() entity.RestaurantInput {
		return entity.RestaurantInput{
			Name: " Restaurant ", Address: " Address ",
			Contacts:    []entity.ContactInput{{Type: " phone ", Value: " 123 "}},
			WorkingTime: []entity.WorkingHours{{DayOfWeek: 1, OpenTime: "09:00", CloseTime: "24:00"}},
		}
	}
	for _, tc := range []struct {
		name   string
		change func(*entity.RestaurantInput)
	}{
		{"blank name", func(in *entity.RestaurantInput) { in.Name = " " }},
		{"blank address", func(in *entity.RestaurantInput) { in.Address = "" }},
		{"null contacts", func(in *entity.RestaurantInput) { in.Contacts = nil }},
		{"null schedule", func(in *entity.RestaurantInput) { in.WorkingTime = nil }},
		{"null byte", func(in *entity.RestaurantInput) { in.Description = "x\x00" }},
		{"blank contact type", func(in *entity.RestaurantInput) { in.Contacts[0].Type = " " }},
		{"blank contact value", func(in *entity.RestaurantInput) { in.Contacts[0].Value = "" }},
		{"invalid weekday", func(in *entity.RestaurantInput) { in.WorkingTime[0].DayOfWeek = 8 }},
		{"duplicate weekday", func(in *entity.RestaurantInput) { in.WorkingTime = append(in.WorkingTime, in.WorkingTime[0]) }},
		{"bad time", func(in *entity.RestaurantInput) { in.WorkingTime[0].OpenTime = "09:60" }},
		{"bad midnight", func(in *entity.RestaurantInput) { in.WorkingTime[0].CloseTime = "24:01" }},
		{"overnight", func(in *entity.RestaurantInput) { in.WorkingTime[0].CloseTime = "08:00" }},
		{"equal times", func(in *entity.RestaurantInput) { in.WorkingTime[0].CloseTime = "09:00:00" }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			repo := &restaurantTestRepository{}
			in := valid()
			tc.change(&in)
			_, _, err := New(repo).SaveRestaurant(context.Background(), in)
			if !errors.Is(err, errs.ErrInvalid) || repo.calls != 0 {
				t.Fatalf("expected validation error before write, got %v, calls=%d", err, repo.calls)
			}
		})
	}
	t.Run("valid and normalized", func(t *testing.T) {
		repo := &restaurantTestRepository{}
		id, created, err := New(repo).SaveRestaurant(context.Background(), valid())
		in := repo.input
		if err != nil || id != 1 || !created || repo.calls != 1 || in.Name != "Restaurant" || in.Address != "Address" ||
			in.Contacts[0] != (entity.ContactInput{Type: "phone", Value: "123"}) ||
			in.WorkingTime[0] != (entity.WorkingHours{DayOfWeek: 1, OpenTime: "09:00:00", CloseTime: "24:00:00"}) {
			t.Fatalf("unexpected save: id=%d created=%v error=%v input=%+v", id, created, err, in)
		}
	})
	t.Run("empty collections", func(t *testing.T) {
		repo := &restaurantTestRepository{}
		in := valid()
		in.Contacts, in.WorkingTime = []entity.ContactInput{}, []entity.WorkingHours{}
		if _, _, err := New(repo).SaveRestaurant(context.Background(), in); err != nil || repo.calls != 1 {
			t.Fatalf("empty collections should be valid: %v", err)
		}
	})
	t.Run("repository error", func(t *testing.T) {
		repo := &restaurantTestRepository{err: errors.New("database failure")}
		id, created, err := New(repo).SaveRestaurant(context.Background(), valid())
		if id != 0 || created || !errors.Is(err, repo.err) {
			t.Fatalf("unexpected error: %d %v %v", id, created, err)
		}
	})
}
