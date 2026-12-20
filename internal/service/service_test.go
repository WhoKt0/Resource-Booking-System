package service

import (
	"context"
	"errors"
	"strings"
	"testing"
	"time"

	"resource-booking/internal/domain"
)

type fakeResources struct {
	domain.ResourceRepository
	saved domain.Resource
	err   error
	calls int
}

func (f *fakeResources) CreateResource(_ context.Context, r domain.Resource) (domain.Resource, error) {
	f.calls++
	f.saved = r
	r.ID = 1
	return r, f.err
}
func (f *fakeResources) GetResource(_ context.Context, id int64) (domain.Resource, error) {
	return domain.Resource{ID: id}, f.err
}

type fakeBookings struct {
	domain.BookingRepository
	calls int
	saved domain.Booking
	err   error
}

func (f *fakeBookings) CreateBooking(_ context.Context, b domain.Booking) (domain.Booking, error) {
	f.calls++
	f.saved = b
	return b, f.err
}
func (f *fakeBookings) UpdateBooking(ctx context.Context, b domain.Booking) (domain.Booking, error) {
	return f.CreateBooking(ctx, b)
}

func TestResourceValidation(t *testing.T) {
	for _, tc := range []struct {
		name  string
		input domain.Resource
		ok    bool
	}{
		{"valid", domain.Resource{Name: " Room ", Type: " room ", Description: " 30 seats "}, true},
		{"maximum_lengths", domain.Resource{Name: strings.Repeat("я", 120), Type: "equipment", Description: strings.Repeat("я", 1000)}, true},
		{"empty_name", domain.Resource{Name: " ", Type: "room"}, false},
		{"long_name", domain.Resource{Name: strings.Repeat("я", 121), Type: "room"}, false},
		{"invalid_type", domain.Resource{Name: "Room", Type: "unknown"}, false},
		{"long_description", domain.Resource{Name: "Room", Type: "workspace", Description: strings.Repeat("я", 1001)}, false},
	} {
		t.Run(tc.name, func(t *testing.T) {
			r := &fakeResources{}
			out, e := NewResource(r).Create(context.Background(), tc.input)
			if tc.ok {
				if e != nil || r.calls != 1 || out.Name != strings.TrimSpace(tc.input.Name) ||
					out.Type != strings.TrimSpace(tc.input.Type) || out.Description != strings.TrimSpace(tc.input.Description) {
					t.Fatalf("unexpected result: %v %v", out, e)
				}
			} else if !errors.Is(e, domain.ErrInvalid) || r.calls != 0 {
				t.Fatalf("invalid input reached repository: %v", e)
			}
		})
	}
}

func TestBookingValidation(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.FixedZone("KZ", 5*3600))
	valid := domain.Booking{ResourceID: 1, UserName: " Student ", StartTime: now, EndTime: now.Add(time.Hour)}
	for _, tc := range []struct {
		name   string
		modify func(*domain.Booking)
	}{
		{"valid", func(b *domain.Booking) {}},
		{"zero_resource", func(b *domain.Booking) { b.ResourceID = 0 }},
		{"empty_name", func(b *domain.Booking) { b.UserName = " " }},
		{"long_name", func(b *domain.Booking) { b.UserName = strings.Repeat("я", 121) }},
		{"reversed", func(b *domain.Booking) { b.EndTime = b.StartTime.Add(-time.Hour) }},
		{"same_time", func(b *domain.Booking) { b.EndTime = b.StartTime }},
		{"missing_start", func(b *domain.Booking) { b.StartTime = time.Time{} }},
		{"missing_end", func(b *domain.Booking) { b.EndTime = time.Time{} }},
	} {
		t.Run(tc.name, func(t *testing.T) {
			b := valid
			tc.modify(&b)
			repo := &fakeBookings{}
			s := NewBooking(repo, &fakeResources{})
			_, e := s.Create(context.Background(), b)
			if tc.name == "valid" {
				if e != nil || repo.calls != 1 || repo.saved.UserName != "Student" ||
					repo.saved.StartTime != b.StartTime.UTC() || repo.saved.EndTime != b.EndTime.UTC() {
					t.Fatalf("invalid normalization: %+v %v", repo.saved, e)
				}
			} else if !errors.Is(e, domain.ErrInvalid) || repo.calls != 0 {
				t.Fatalf("expected validation failure, got %v", e)
			}
		})
	}
}

func TestMissingResource(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	b := domain.Booking{ResourceID: 1, UserName: "Student", StartTime: now, EndTime: now.Add(time.Hour)}
	repo := &fakeBookings{}
	_, e := NewBooking(repo, &fakeResources{err: domain.ErrNotFound}).Create(context.Background(), b)
	if !errors.Is(e, domain.ErrNotFound) || repo.calls != 0 {
		t.Fatalf("expected missing resource, got %v", e)
	}
}

func TestConflictPropagation(t *testing.T) {
	now := time.Date(2027, 1, 10, 9, 0, 0, 0, time.UTC)
	b := domain.Booking{ID: 2, ResourceID: 1, UserName: "Student", StartTime: now, EndTime: now.Add(time.Hour)}
	s := NewBooking(&fakeBookings{err: domain.ErrConflict}, &fakeResources{})
	if _, e := s.Create(context.Background(), b); !errors.Is(e, domain.ErrConflict) {
		t.Fatal(e)
	}
	if _, e := s.Update(context.Background(), b); !errors.Is(e, domain.ErrConflict) {
		t.Fatal(e)
	}
}
