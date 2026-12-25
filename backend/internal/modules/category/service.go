package category

import "context"

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo} }

func (s *Service) List(ctx context.Context) (List, error) { return s.repo.Categories(ctx) }
