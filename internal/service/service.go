package service

import (
	"context"
	"fmt"
	"resource-booking/internal/domain"
	"strings"
	"unicode/utf8"
)

type ResourceService struct{ repo domain.ResourceRepository }

func NewResource(repo domain.ResourceRepository) *ResourceService {
	return &ResourceService{repo: repo}
}

func validateResource(r *domain.Resource) error {
	r.Name = strings.TrimSpace(r.Name)
	r.Type = strings.TrimSpace(r.Type)
	r.Description = strings.TrimSpace(r.Description)
	if r.Name == "" || utf8.RuneCountInString(r.Name) > 120 {
		return fmt.Errorf("%w: name must contain 1–120 characters", domain.ErrInvalid)
	}
	switch r.Type {
	case "room", "equipment", "workspace":
	default:
		return fmt.Errorf("%w: type must be room, equipment or workspace", domain.ErrInvalid)
	}
	if utf8.RuneCountInString(r.Description) > 1000 {
		return fmt.Errorf("%w: description must not exceed 1000 characters", domain.ErrInvalid)
	}
	return nil
}
func (s *ResourceService) Create(ctx context.Context, r domain.Resource) (domain.Resource, error) {
	if e := validateResource(&r); e != nil {
		return domain.Resource{}, e
	}
	return s.repo.CreateResource(ctx, r)
}
func (s *ResourceService) List(ctx context.Context) ([]domain.Resource, error) {
	return s.repo.ListResources(ctx)
}
func (s *ResourceService) Get(ctx context.Context, id int64) (domain.Resource, error) {
	return s.repo.GetResource(ctx, id)
}
func (s *ResourceService) Update(ctx context.Context, r domain.Resource) (domain.Resource, error) {
	if e := validateResource(&r); e != nil {
		return domain.Resource{}, e
	}
	return s.repo.UpdateResource(ctx, r)
}
func (s *ResourceService) Delete(ctx context.Context, id int64) error {
	return s.repo.DeleteResource(ctx, id)
}
