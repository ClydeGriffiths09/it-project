package catalog

import (
	"context"
	"errors"
	"testing"
	"time"

	"project/internal/domain/errs"
)

type availabilityTestRepository struct {
	Repository
	adminID, dishID int64
	archived        *bool
	stoppedUntil    *time.Time
	calls           int
}

func (r *availabilityTestRepository) UpdateDishAvailability(_ context.Context, adminID, dishID int64, archived *bool, stoppedUntil *time.Time) error {
	r.adminID, r.dishID = adminID, dishID
	r.archived, r.stoppedUntil = archived, stoppedUntil
	r.calls++
	return nil
}

func TestStopAndArchiveAreIndependent(t *testing.T) {
	repo := &availabilityTestRepository{}
	service := New(repo)
	before := time.Now()

	if err := service.SetDishState(t.Context(), 5, 42, "stop", true); err != nil {
		t.Fatal(err)
	}
	if repo.adminID != 5 || repo.dishID != 42 || repo.archived != nil || repo.stoppedUntil == nil {
		t.Fatalf("unexpected stop update: %+v", repo)
	}
	moscow := time.FixedZone("MSK", 3*60*60)
	deadline := repo.stoppedUntil.In(moscow)
	if !deadline.After(before) || deadline.After(time.Now().Add(24*time.Hour)) ||
		deadline.Hour() != 0 || deadline.Minute() != 0 || deadline.Second() != 0 || deadline.Nanosecond() != 0 {
		t.Fatalf("stop deadline = %v, want the next Moscow midnight", deadline)
	}

	if err := service.SetDishState(t.Context(), 5, 42, "stop", false); err != nil {
		t.Fatal(err)
	}
	if repo.stoppedUntil != nil || repo.archived != nil {
		t.Fatalf("clearing stop should only clear the deadline: %+v", repo)
	}

	if err := service.SetDishState(t.Context(), 5, 42, "archive", true); err != nil {
		t.Fatal(err)
	}
	if repo.archived == nil || !*repo.archived || repo.stoppedUntil != nil {
		t.Fatalf("archive should only change the archived flag: %+v", repo)
	}
	if err := service.SetDishState(t.Context(), 5, 42, "unknown", true); !errors.Is(err, errs.ErrInvalid) || repo.calls != 3 {
		t.Fatalf("invalid state reached the repository: calls=%d err=%v", repo.calls, err)
	}
}
