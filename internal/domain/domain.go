package domain

import (
	"context"
	"errors"
	"time"
)

var (
	ErrNotFound = errors.New("record not found")
	ErrConflict = errors.New("booking overlaps or resource has bookings")
	ErrInvalid  = errors.New("invalid input")
)

type Resource struct {
	ID                      int64
	Name, Type, Description string
}

type Booking struct {
	ID, ResourceID     int64
	UserName           string
	StartTime, EndTime time.Time
}

// Interfaces keep the service independent of SQL and allow test substitutes.
type ResourceRepository interface {
	CreateResource(context.Context, Resource) (Resource, error)
	ListResources(context.Context) ([]Resource, error)
	GetResource(context.Context, int64) (Resource, error)
	UpdateResource(context.Context, Resource) (Resource, error)
	DeleteResource(context.Context, int64) error
}

type BookingRepository interface {
	CreateBooking(context.Context, Booking) (Booking, error)
	ListBookings(context.Context) ([]Booking, error)
	GetBooking(context.Context, int64) (Booking, error)
	UpdateBooking(context.Context, Booking) (Booking, error)
	DeleteBooking(context.Context, int64) error
}
