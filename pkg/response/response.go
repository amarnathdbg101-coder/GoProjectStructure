// Package response provides standardized JSON response envelopes and safe request body decoding.
package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"log/slog"
	"net/http"
)

// Response defines the uniform JSON payload envelope.
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
}

// JSON safely marshals and writes any data as JSON with the specified HTTP status code.
// It serializes the payload before writing HTTP headers to prevent broken partial streams.
func JSON(w http.ResponseWriter, status int, data any) {
	bytes, err := json.Marshal(data)
	if err != nil {
		slog.Error("failed to serialize JSON response", "err", err)
		w.Header().Set("Content-Type", "application/json; charset=utf-8")
		w.WriteHeader(http.StatusInternalServerError)
		_, _ = w.Write([]byte(`{"success":false,"error":"Internal JSON serialization error"}`))
		return
	}

	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(status)
	_, _ = w.Write(bytes)
}

// Success writes an HTTP 200 OK standard response envelope.
func Success(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusOK, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Created writes an HTTP 201 Created standard response envelope.
func Created(w http.ResponseWriter, message string, data any) {
	JSON(w, http.StatusCreated, Response{
		Success: true,
		Message: message,
		Data:    data,
	})
}

// Error writes a standardized error envelope with the provided status code.
func Error(w http.ResponseWriter, status int, errMessage string) {
	JSON(w, status, Response{
		Success: false,
		Error:   errMessage,
	})
}

// Message writes a simple message envelope without extra data payload.
func Message(w http.ResponseWriter, status int, message string) {
	isSuccess := status >= 200 && status < 300
	JSON(w, status, Response{
		Success: isSuccess,
		Message: message,
	})
}

// DecodeJSON safely reads and decodes JSON from a request body into the target destination.
// It limits request size to maxBytes (default 1MB if 0) to prevent memory exhaustion DoS attacks,
// and rejects unknown/unexpected fields.
func DecodeJSON(w http.ResponseWriter, r *http.Request, dst any, maxBytes int64) error {
	if maxBytes <= 0 {
		maxBytes = 1048576 // 1 MB default limit
	}

	// Limit request body size
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)

	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields() // Reject unexpected fields

	if err := decoder.Decode(dst); err != nil {
		var syntaxError *json.SyntaxError
		var unmarshalTypeError *json.UnmarshalTypeError

		switch {
		case errors.As(err, &syntaxError):
			return fmt.Errorf("malformed JSON at position %d", syntaxError.Offset)
		case errors.Is(err, io.ErrUnexpectedEOF):
			return errors.New("malformed or incomplete JSON body")
		case errors.As(err, &unmarshalTypeError):
			return fmt.Errorf("field '%s' contains invalid type (expected %s)", unmarshalTypeError.Field, unmarshalTypeError.Type)
		case errors.Is(err, io.EOF):
			return errors.New("request body must not be empty")
		default:
			return err
		}
	}

	// Ensure there is no additional trailing data after the JSON object
	if err := decoder.Decode(&struct{}{}); err != io.EOF {
		return errors.New("request body must contain only a single JSON object")
	}

	return nil
}
