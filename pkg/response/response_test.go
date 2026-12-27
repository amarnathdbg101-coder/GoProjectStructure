package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/amarnathdbg101-coder/GoProjectStructure/pkg/response"
)

func TestResponse_Success(t *testing.T) {
	rec := httptest.NewRecorder()
	response.Success(rec, "operation completed", map[string]string{"foo": "bar"})

	if rec.Code != http.StatusOK {
		t.Fatalf("expected status 200, got %d", rec.Code)
	}
	var res response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to parse json response: %v", err)
	}
	if !res.Success {
		t.Error("expected success true")
	}
	if res.Message != "operation completed" {
		t.Errorf("expected message 'operation completed', got %q", res.Message)
	}
}

func TestResponse_Error(t *testing.T) {
	rec := httptest.NewRecorder()
	response.Error(rec, http.StatusBadRequest, "invalid parameter")

	if rec.Code != http.StatusBadRequest {
		t.Fatalf("expected status 400, got %d", rec.Code)
	}
	var res response.Response
	if err := json.Unmarshal(rec.Body.Bytes(), &res); err != nil {
		t.Fatalf("failed to parse json response: %v", err)
	}
	if res.Success {
		t.Error("expected success false")
	}
	if res.Error != "invalid parameter" {
		t.Errorf("expected error 'invalid parameter', got %q", res.Error)
	}
}

func TestDecodeJSONRejectsUnknownFieldsAndOversizedBodies(t *testing.T) {
	type request struct {
		Name string `json:"name"`
	}
	tests := []struct {
		name string
		body string
		max  int64
	}{
		{name: "unknown field", body: `{"name":"ok","role":"admin"}`, max: 100},
		{name: "oversized body", body: `{"name":"this body is over the limit"}`, max: 8},
		{name: "trailing JSON value", body: `{"name":"ok"} {}`, max: 100},
	}
	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(test.body))
			rec := httptest.NewRecorder()
			var dest request
			if err := response.DecodeJSON(rec, req, &dest, test.max); err == nil {
				t.Fatal("expected JSON decoding to fail")
			}
		})
	}
}
