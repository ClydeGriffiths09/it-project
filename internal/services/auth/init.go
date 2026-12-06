package auth

import "time"

func New(admins AdminRepository, sessions SessionRepository, ttl time.Duration) *Service {
	return &Service{admins: admins, sessions: sessions, ttl: ttl}
}
