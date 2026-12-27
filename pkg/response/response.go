// Package response provides standardized JSON response envelopes powered by gox/httpx.
package response

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"

	"github.com/amarnathdbg101-coder/gox/httpx"
)

// Response defines the uniform JSON payload envelope.
type Response struct {
	Success bool   `json:"success"`
	Message string `json:"message,omitempty"`
	Data    any    `json:"data,omitempty"`
	Error   string `json:"error,omitempty"`
	Details any    `json:"details,omitempty"`
}

func JSON(w http.ResponseWriter, status int, data any) {
	httpx.WriteJSON(w, status, data)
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

func ErrorWithDetails(w http.ResponseWriter, status int, errMessage string, details any) {
	JSON(w, status, Response{
		Success: false,
		Error:   errMessage,
		Details: details,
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

func DecodeJSON(w http.ResponseWriter, r *http.Request, dest any, maxBytes int64) error {
	if maxBytes <= 0 {
		return errors.New("maximum JSON body size must be positive")
	}
	r.Body = http.MaxBytesReader(w, r.Body, maxBytes)
	decoder := json.NewDecoder(r.Body)
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(dest); err != nil {
		return fmt.Errorf("decode JSON request: %w", err)
	}
	var extra any
	if err := decoder.Decode(&extra); !errors.Is(err, io.EOF) {
		if err == nil {
			return errors.New("decode JSON request: body must contain a single JSON value")
		}
		return fmt.Errorf("decode JSON request: %w", err)
	}
	return nil
}
