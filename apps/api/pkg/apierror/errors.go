// Package apierror defines typed HTTP error responses used across the API.
// Handlers return *APIError values; the global error handler (GlobalErrorHandler)
// registered on fiber.Config.ErrorHandler serialises them into a consistent JSON shape.
package apierror

import (
	"errors"
	"net/http"

	"github.com/gofiber/fiber/v2"
)

// APIError is the canonical error type returned by all handlers and use cases.
//
// JSON shape on the wire:
//
//	{ "message": "bad request", "detail": "title is required", "request_id": "abc" }
type APIError struct {
	// HTTP status code — never serialised, used by GlobalErrorHandler
	Code int `json:"-"`
	// Short, user-facing message (stable across releases)
	Message string `json:"message"`
	// Optional extra context (validation details, field names)
	Detail string `json:"detail,omitempty"`
	// Injected by GlobalErrorHandler from the X-Request-ID local
	RequestID string `json:"request_id,omitempty"`
}

func (e *APIError) Error() string { return e.Message }

// ── Constructors ─────────────────────────────────────────────────────────────

func BadRequest(detail string) *APIError {
	return &APIError{Code: http.StatusBadRequest, Message: "bad request", Detail: detail}
}
func Unauthorized(detail string) *APIError {
	return &APIError{Code: http.StatusUnauthorized, Message: "unauthorized", Detail: detail}
}
func Forbidden(detail string) *APIError {
	return &APIError{Code: http.StatusForbidden, Message: "forbidden", Detail: detail}
}
func NotFound(resource string) *APIError {
	return &APIError{Code: http.StatusNotFound, Message: resource + " not found"}
}
func Conflict(detail string) *APIError {
	return &APIError{Code: http.StatusConflict, Message: "conflict", Detail: detail}
}
func UnprocessableEntity(detail string) *APIError {
	return &APIError{Code: http.StatusUnprocessableEntity, Message: "validation failed", Detail: detail}
}
func Internal() *APIError {
	return &APIError{Code: http.StatusInternalServerError, Message: "internal server error"}
}

// ── Global error handler ──────────────────────────────────────────────────────

// GlobalErrorHandler is registered as fiber.Config.ErrorHandler.
// It is the single place that maps errors → HTTP responses, so individual
// handlers never call c.Status(...).JSON(...) on errors — they just return err.
func GlobalErrorHandler(c *fiber.Ctx, err error) error {
	reqID, _ := c.Locals("request_id").(string)

	// 1. Our own typed errors
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		apiErr.RequestID = reqID
		return c.Status(apiErr.Code).JSON(apiErr)
	}

	// 2. Fiber built-ins (e.g. 404 from unmatched route, 405 method not allowed)
	var fiberErr *fiber.Error
	if errors.As(err, &fiberErr) {
		return c.Status(fiberErr.Code).JSON(&APIError{
			Code:      fiberErr.Code,
			Message:   http.StatusText(fiberErr.Code),
			Detail:    fiberErr.Message,
			RequestID: reqID,
		})
	}

	// 3. Unhandled errors — always 500, never leak internals
	return c.Status(http.StatusInternalServerError).JSON(&APIError{
		Code:      http.StatusInternalServerError,
		Message:   "internal server error",
		RequestID: reqID,
	})
}
