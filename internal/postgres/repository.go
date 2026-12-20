package postgres

import (
	"context"
	"errors"
	"fmt"
	"resource-booking/internal/domain"

	"github.com/jackc/pgx/v5"
	"github.com/jackc/pgx/v5/pgconn"
	"github.com/jackc/pgx/v5/pgxpool"
)

type Repository struct{ pool *pgxpool.Pool }

func New(pool *pgxpool.Pool) *Repository { return &Repository{pool: pool} }

var _ domain.ResourceRepository = (*Repository)(nil)
var _ domain.BookingRepository = (*Repository)(nil)

func translate(err error, deleting bool) error {
	if err == nil {
		return nil
	}
	if errors.Is(err, pgx.ErrNoRows) {
		return domain.ErrNotFound
	}
	var p *pgconn.PgError
	if errors.As(err, &p) {
		switch p.Code {
		case "23P01":
			return fmt.Errorf("%w: resource already booked for this interval", domain.ErrConflict)
		case "23503":
			if deleting {
				return fmt.Errorf("%w: delete bookings before deleting resource", domain.ErrConflict)
			}
			return fmt.Errorf("%w: referenced resource not found", domain.ErrNotFound)
		case "23514", "22001", "23502":
			return fmt.Errorf("%w: database constraint rejected input", domain.ErrInvalid)
		}
	}
	return err
}

const resColumns = "id, name, type, description"
const bookColumns = "id, resource_id, user_name, start_time, end_time"

type scanner interface{ Scan(...any) error }

func scanResource(row scanner) (domain.Resource, error) {
	var r domain.Resource
	err := row.Scan(&r.ID, &r.Name, &r.Type, &r.Description)
	return r, translate(err, false)
}
func scanBooking(row scanner) (domain.Booking, error) {
	var b domain.Booking
	err := row.Scan(&b.ID, &b.ResourceID, &b.UserName, &b.StartTime, &b.EndTime)
	if err == nil {
		b.StartTime = b.StartTime.UTC()
		b.EndTime = b.EndTime.UTC()
	}
	return b, translate(err, false)
}
func (r *Repository) CreateResource(ctx context.Context, v domain.Resource) (domain.Resource, error) {
	return scanResource(r.pool.QueryRow(ctx, "INSERT INTO resources(name,type,description) VALUES($1,$2,$3) RETURNING "+resColumns, v.Name, v.Type, v.Description))
}
func (r *Repository) GetResource(ctx context.Context, id int64) (domain.Resource, error) {
	return scanResource(r.pool.QueryRow(ctx, "SELECT "+resColumns+" FROM resources WHERE id=$1", id))
}
func (r *Repository) ListResources(ctx context.Context) ([]domain.Resource, error) {
	rows, err := r.pool.Query(ctx, "SELECT "+resColumns+" FROM resources ORDER BY id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Resource, 0)
	for rows.Next() {
		v, e := scanResource(rows)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (r *Repository) UpdateResource(ctx context.Context, v domain.Resource) (domain.Resource, error) {
	return scanResource(r.pool.QueryRow(ctx, "UPDATE resources SET name=$1,type=$2,description=$3 WHERE id=$4 RETURNING "+resColumns, v.Name, v.Type, v.Description, v.ID))
}
func (r *Repository) DeleteResource(ctx context.Context, id int64) error {
	t, e := r.pool.Exec(ctx, "DELETE FROM resources WHERE id=$1", id)
	if e != nil {
		return translate(e, true)
	}
	if t.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
func (r *Repository) CreateBooking(ctx context.Context, v domain.Booking) (domain.Booking, error) {
	return scanBooking(r.pool.QueryRow(ctx, "INSERT INTO bookings(resource_id,user_name,start_time,end_time) VALUES($1,$2,$3,$4) RETURNING "+bookColumns, v.ResourceID, v.UserName, v.StartTime, v.EndTime))
}
func (r *Repository) GetBooking(ctx context.Context, id int64) (domain.Booking, error) {
	return scanBooking(r.pool.QueryRow(ctx, "SELECT "+bookColumns+" FROM bookings WHERE id=$1", id))
}
func (r *Repository) ListBookings(ctx context.Context) ([]domain.Booking, error) {
	rows, err := r.pool.Query(ctx, "SELECT "+bookColumns+" FROM bookings ORDER BY start_time,id")
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	result := make([]domain.Booking, 0)
	for rows.Next() {
		v, e := scanBooking(rows)
		if e != nil {
			return nil, e
		}
		result = append(result, v)
	}
	return result, rows.Err()
}
func (r *Repository) UpdateBooking(ctx context.Context, v domain.Booking) (domain.Booking, error) {
	return scanBooking(r.pool.QueryRow(ctx, "UPDATE bookings SET resource_id=$1,user_name=$2,start_time=$3,end_time=$4 WHERE id=$5 RETURNING "+bookColumns, v.ResourceID, v.UserName, v.StartTime, v.EndTime, v.ID))
}
func (r *Repository) DeleteBooking(ctx context.Context, id int64) error {
	t, e := r.pool.Exec(ctx, "DELETE FROM bookings WHERE id=$1", id)
	if e != nil {
		return translate(e, false)
	}
	if t.RowsAffected() == 0 {
		return domain.ErrNotFound
	}
	return nil
}
