package media

import "log/slog"

type Service struct {
	repo    Repository
	storage Storage
	logger  *slog.Logger
}
