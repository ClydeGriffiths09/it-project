package admin

import "time"

type Service struct {
	categories CategoryRepository
	dishes     DishRepository
	admins     AdminRepository
	sessions   SessionRepository
	ttl        time.Duration
}
