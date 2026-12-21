package httpapi

import (
	"resource-booking/internal/domain"
	"time"
)

type ResourceRequest struct {
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}
type ResourceResponse struct {
	ID          int64  `json:"id"`
	Name        string `json:"name"`
	Type        string `json:"type"`
	Description string `json:"description"`
}

func (r ResourceRequest) entity(id int64) domain.Resource {
	return domain.Resource{ID: id, Name: r.Name, Type: r.Type, Description: r.Description}
}
func resourceDTO(r domain.Resource) ResourceResponse {
	return ResourceResponse{r.ID, r.Name, r.Type, r.Description}
}

type BookingRequest struct {
	ResourceID int64     `json:"resource_id"`
	UserName   string    `json:"user_name"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
}
type BookingResponse struct {
	ID         int64     `json:"id"`
	ResourceID int64     `json:"resource_id"`
	UserName   string    `json:"user_name"`
	StartTime  time.Time `json:"start_time"`
	EndTime    time.Time `json:"end_time"`
}

func (b BookingRequest) entity(id int64) domain.Booking {
	return domain.Booking{ID: id, ResourceID: b.ResourceID, UserName: b.UserName, StartTime: b.StartTime, EndTime: b.EndTime}
}
func bookingDTO(b domain.Booking) BookingResponse {
	return BookingResponse{b.ID, b.ResourceID, b.UserName, b.StartTime, b.EndTime}
}

type ErrorResponse struct {
	Error ErrorDetail `json:"error"`
}
type ErrorDetail struct {
	Code    string `json:"code"`
	Message string `json:"message"`
}
