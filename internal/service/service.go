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

type BookingService struct {
	repo      domain.BookingRepository
	resources domain.ResourceRepository
}

func NewBooking(repo domain.BookingRepository, resources domain.ResourceRepository) *BookingService {
	return &BookingService{repo: repo, resources: resources}
}
func validateBooking(b *domain.Booking) error {
	b.UserName = strings.TrimSpace(b.UserName)
	if b.ResourceID <= 0 {
		return fmt.Errorf("%w: resource_id must be positive", domain.ErrInvalid)
	}
	if b.UserName == "" || utf8.RuneCountInString(b.UserName) > 120 {
		return fmt.Errorf("%w: user_name must contain 1–120 characters", domain.ErrInvalid)
	}
	if b.StartTime.IsZero() || b.EndTime.IsZero() || !b.EndTime.After(b.StartTime) {
		return fmt.Errorf("%w: end_time must be later than start_time", domain.ErrInvalid)
	}
	b.StartTime = b.StartTime.UTC()
	b.EndTime = b.EndTime.UTC()
	return nil
}
func (s *BookingService) Create(ctx context.Context, b domain.Booking) (domain.Booking, error) {
	if e := validateBooking(&b); e != nil {
		return domain.Booking{}, e
	}
	if _, e := s.resources.GetResource(ctx, b.ResourceID); e != nil {
		return domain.Booking{}, e
	}
	return s.repo.CreateBooking(ctx, b)
}
func (s *BookingService) List(ctx context.Context) ([]domain.Booking, error) {
	return s.repo.ListBookings(ctx)
}
func (s *BookingService) Get(ctx context.Context, id int64) (domain.Booking, error) {
	return s.repo.GetBooking(ctx, id)
}
func (s *BookingService) Update(ctx context.Context, b domain.Booking) (domain.Booking, error) {
	if e := validateBooking(&b); e != nil {
		return domain.Booking{}, e
	}
	if _, e := s.resources.GetResource(ctx, b.ResourceID); e != nil {
		return domain.Booking{}, e
	}
	return s.repo.UpdateBooking(ctx, b)
}
func (s *BookingService) Delete(ctx context.Context, id int64) error {
	return s.repo.DeleteBooking(ctx, id)
}
