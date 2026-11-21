package response_test

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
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
		t.Errorf("expected success true, got false")
	}
	if res.Message != "operation completed" {
		t.Errorf("expected message 'operation completed', got '%s'", res.Message)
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
		t.Errorf("expected success false, got true")
	}
	if res.Error != "invalid parameter" {
		t.Errorf("expected error 'invalid parameter', got '%s'", res.Error)
	}
}
