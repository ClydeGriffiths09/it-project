package admin

import "time"

func New(admins AdminRepository, sessions SessionRepository, categories CategoryRepository, ttl time.Duration) *Service {
	return &Service{admins: admins, sessions: sessions, categories: categories, ttl: ttl}
}
