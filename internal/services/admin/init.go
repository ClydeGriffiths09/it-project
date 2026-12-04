package admin

func New(repo CategoryRepository) *Service {
	return &Service{categories: repo}
}
