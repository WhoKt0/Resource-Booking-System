package httpapi

import (
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
	"resource-booking/internal/domain"
	"resource-booking/internal/service"
	"strconv"
	"strings"

	"github.com/gin-gonic/gin"
)

//go:embed swagger/* web/*
var assets embed.FS

type Handler struct {
	resources *service.ResourceService
	bookings  *service.BookingService
}

func NewRouter(resources *service.ResourceService, bookings *service.BookingService) *gin.Engine {
	h := Handler{resources, bookings}
	r := gin.New()
	r.Use(gin.Logger(), errorMiddleware(), gin.CustomRecovery(func(c *gin.Context, v any) {
		fail(c, fmt.Errorf("panic: %v", v))
	}))
	r.HandleMethodNotAllowed = true
	r.NoRoute(func(c *gin.Context) { fail(c, domain.ErrNotFound) })
	r.NoMethod(func(c *gin.Context) {
		c.JSON(http.StatusMethodNotAllowed, ErrorResponse{ErrorDetail{"method_not_allowed", "method not allowed"}})
	})
	r.GET("/health", func(c *gin.Context) { c.JSON(http.StatusOK, gin.H{"status": "ok"}) })
	r.GET("/", webAsset("index.html", "text/html; charset=utf-8"))
	r.GET("/web/app.css", webAsset("app.css", "text/css; charset=utf-8"))
	r.GET("/web/app.js", webAsset("app.js", "application/javascript; charset=utf-8"))
	r.GET("/swagger", func(c *gin.Context) { c.Redirect(http.StatusTemporaryRedirect, "/swagger/index.html") })
	r.GET("/swagger/*file", func(c *gin.Context) {
		f := strings.TrimPrefix(c.Param("file"), "/")
		if f == "" {
			f = "index.html"
		}
		b, e := assets.ReadFile("swagger/" + f)
		if e != nil {
			fail(c, domain.ErrNotFound)
			return
		}
		typ := map[string]string{"index.html": "text/html; charset=utf-8", "openapi.json": "application/json", "swagger-ui.css": "text/css", "swagger-ui-bundle.js": "application/javascript", "LICENSE": "text/plain"}[f]
		if typ == "" {
			typ = "application/octet-stream"
		}
		c.Data(http.StatusOK, typ, b)
	})
	a := r.Group("/api")
	a.POST("/resources", h.createResource)
	a.GET("/resources", h.listResources)
	a.GET("/resources/:id", h.getResource)
	a.PUT("/resources/:id", h.updateResource)
	a.DELETE("/resources/:id", h.deleteResource)
	a.POST("/bookings", h.createBooking)
	a.GET("/bookings", h.listBookings)
	a.GET("/bookings/:id", h.getBooking)
	a.PUT("/bookings/:id", h.updateBooking)
	a.DELETE("/bookings/:id", h.deleteBooking)
	return r
}

// The web client is embedded in the executable and uses the same-origin REST API.
func webAsset(name, contentType string) gin.HandlerFunc {
	return func(c *gin.Context) {
		body, err := assets.ReadFile("web/" + name)
		if err != nil {
			fail(c, fmt.Errorf("embedded web asset unavailable: %w", err))
			return
		}
		c.Header("Cache-Control", "no-cache")
		c.Header("X-Content-Type-Options", "nosniff")
		c.Data(http.StatusOK, contentType, body)
	}
}

func fail(c *gin.Context, e error) { _ = c.Error(e); c.Abort() }
func errorMiddleware() gin.HandlerFunc {
	return func(c *gin.Context) {
		c.Next()
		if len(c.Errors) == 0 || c.Writer.Written() {
			return
		}
		e := c.Errors.Last().Err
		status, code, message := 500, "internal_error", "internal server error"
		switch {
		case errors.Is(e, domain.ErrInvalid):
			status, code, message = 400, "invalid_input", publicMessage(e, domain.ErrInvalid)
		case errors.Is(e, domain.ErrNotFound):
			status, code, message = 404, "not_found", publicMessage(e, domain.ErrNotFound)
		case errors.Is(e, domain.ErrConflict):
			status, code, message = 409, "conflict", publicMessage(e, domain.ErrConflict)
		default:
			slog.Error("request failed", "error", e, "method", c.Request.Method, "path", c.FullPath())
		}
		c.JSON(status, ErrorResponse{ErrorDetail{code, message}})
	}
}
func publicMessage(e, base error) string {
	return strings.TrimPrefix(e.Error(), base.Error()+": ")
}
func parseID(c *gin.Context) (int64, bool) {
	id, e := strconv.ParseInt(c.Param("id"), 10, 64)
	if e != nil || id <= 0 {
		fail(c, fmt.Errorf("%w: id must be a positive integer", domain.ErrInvalid))
		return 0, false
	}
	return id, true
}
func decode(c *gin.Context, dst any) bool {
	c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, 65536)
	d := json.NewDecoder(c.Request.Body)
	d.DisallowUnknownFields()
	if e := d.Decode(dst); e != nil {
		fail(c, fmt.Errorf("%w: malformed body or invalid field type", domain.ErrInvalid))
		return false
	}
	if e := d.Decode(new(any)); e != io.EOF {
		fail(c, fmt.Errorf("%w: expected one JSON object", domain.ErrInvalid))
		return false
	}
	return true
}
func (h Handler) createResource(c *gin.Context) {
	var req ResourceRequest
	if !decode(c, &req) {
		return
	}
	v, e := h.resources.Create(c.Request.Context(), req.entity(0))
	if e != nil {
		fail(c, e)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/resources/%d", v.ID))
	c.JSON(201, resourceDTO(v))
}
func (h Handler) listResources(c *gin.Context) {
	values, e := h.resources.List(c.Request.Context())
	if e != nil {
		fail(c, e)
		return
	}
	out := make([]ResourceResponse, 0, len(values))
	for _, v := range values {
		out = append(out, resourceDTO(v))
	}
	c.JSON(200, out)
}
func (h Handler) getResource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, e := h.resources.Get(c.Request.Context(), id)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(200, resourceDTO(v))
}
func (h Handler) updateResource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req ResourceRequest
	if !decode(c, &req) {
		return
	}
	v, e := h.resources.Update(c.Request.Context(), req.entity(id))
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(200, resourceDTO(v))
}
func (h Handler) deleteResource(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if e := h.resources.Delete(c.Request.Context(), id); e != nil {
		fail(c, e)
		return
	}
	c.Status(204)
}
func (h Handler) createBooking(c *gin.Context) {
	var req BookingRequest
	if !decode(c, &req) {
		return
	}
	v, e := h.bookings.Create(c.Request.Context(), req.entity(0))
	if e != nil {
		fail(c, e)
		return
	}
	c.Header("Location", fmt.Sprintf("/api/bookings/%d", v.ID))
	c.JSON(201, bookingDTO(v))
}
func (h Handler) listBookings(c *gin.Context) {
	values, e := h.bookings.List(c.Request.Context())
	if e != nil {
		fail(c, e)
		return
	}
	out := make([]BookingResponse, 0, len(values))
	for _, v := range values {
		out = append(out, bookingDTO(v))
	}
	c.JSON(200, out)
}
func (h Handler) getBooking(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	v, e := h.bookings.Get(c.Request.Context(), id)
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(200, bookingDTO(v))
}
func (h Handler) updateBooking(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	var req BookingRequest
	if !decode(c, &req) {
		return
	}
	v, e := h.bookings.Update(c.Request.Context(), req.entity(id))
	if e != nil {
		fail(c, e)
		return
	}
	c.JSON(200, bookingDTO(v))
}
func (h Handler) deleteBooking(c *gin.Context) {
	id, ok := parseID(c)
	if !ok {
		return
	}
	if e := h.bookings.Delete(c.Request.Context(), id); e != nil {
		fail(c, e)
		return
	}
	c.Status(204)
}
