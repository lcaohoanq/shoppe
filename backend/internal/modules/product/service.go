package product

import (
	"context"
	"encoding/json"
)

type Service struct{ repo Repository }

func NewService(repo Repository) *Service { return &Service{repo} }

func (s *Service) Detail(ctx context.Context, id int64) (json.RawMessage, error) {
	return s.repo.Product(ctx, id)
}

func (s *Service) List(ctx context.Context, f filters) (List, error) {
	products, total, err := s.repo.Search(ctx, f)
	if err != nil {
		return List{}, err
	}
	data := List{Products: products}
	data.Pagination = map[string]int64{"page": f.page, "limit": f.limit, "page_size": (total + f.limit - 1) / f.limit}
	return data, nil
}
