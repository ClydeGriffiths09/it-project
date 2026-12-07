package showcase

import (
	"context"
	"fmt"
	"strings"
	"time"

	"project/internal/domain/entity"
	"project/internal/domain/errs"
)

func (s *Service) SaveRestaurant(ctx context.Context, in entity.RestaurantInput) (int64, bool, error) {
	if err := validateRestaurant(&in); err != nil {
		return 0, false, fmt.Errorf("showcase.SaveRestaurant.validate: %w", err)
	}
	id, created, err := s.repo.SaveRestaurant(ctx, in)
	if err != nil {
		return 0, false, fmt.Errorf("showcase.SaveRestaurant.save: %w", err)
	}
	return id, created, nil
}

func validateRestaurant(in *entity.RestaurantInput) error {
	for _, field := range []*string{in.Name, in.Address} {
		if field != nil && (strings.TrimSpace(*field) == "" || strings.ContainsRune(*field, 0)) {
			return errs.ErrInvalid
		}
	}
	if in.Name != nil {
		name := strings.TrimSpace(*in.Name)
		in.Name = &name
	}
	if in.Address != nil {
		address := strings.TrimSpace(*in.Address)
		in.Address = &address
	}
	if in.Description != nil && strings.ContainsRune(*in.Description, 0) {
		return errs.ErrInvalid
	}
	for i := range in.Contacts {
		contact := &in.Contacts[i]
		contact.Type = strings.TrimSpace(contact.Type)
		contact.Value = strings.TrimSpace(contact.Value)
		if contact.Type == "" || contact.Value == "" || strings.ContainsRune(contact.Type, 0) || strings.ContainsRune(contact.Value, 0) {
			return errs.ErrInvalid
		}
	}
	var days [8]bool
	for i := range in.WorkingTime {
		day := &in.WorkingTime[i]
		if day.DayOfWeek < 1 || day.DayOfWeek > 7 || days[day.DayOfWeek] {
			return errs.ErrInvalid
		}
		open, openOK := normalizeHours(day.OpenTime)
		close, closeOK := normalizeHours(day.CloseTime)
		if !openOK || !closeOK || open >= close {
			return errs.ErrInvalid
		}
		days[day.DayOfWeek] = true
		day.OpenTime, day.CloseTime = open, close
	}
	return nil
}

func normalizeHours(value string) (string, bool) {
	value = strings.TrimSpace(value)
	if value == "24:00" || value == "24:00:00" {
		return "24:00:00", true
	}
	for _, layout := range []string{"15:04", "15:04:05"} {
		parsed, err := time.Parse(layout, value)
		if err == nil && parsed.Format(layout) == value {
			return parsed.Format("15:04:05"), true
		}
	}
	return "", false
}
