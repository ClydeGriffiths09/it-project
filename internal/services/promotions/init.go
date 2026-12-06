package promotions

func New(repo Repository) *Service {
	return &Service{repo: repo}
}
