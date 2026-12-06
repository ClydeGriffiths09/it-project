package auth

import "time"

type Service struct {
	admins   AdminRepository
	sessions SessionRepository
	ttl      time.Duration
}
