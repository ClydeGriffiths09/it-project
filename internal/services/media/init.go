package media

import "log/slog"

func New(repo Repository, storage Storage, logger *slog.Logger) *Service {
	return &Service{repo: repo, storage: storage, logger: logger}
}
