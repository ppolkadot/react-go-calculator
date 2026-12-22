package api

import (
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestCalculateEndpointReturnsResult(t *testing.T) {
	response := request(http.MethodPost, `{"operation":"divide","operands":[10,2]}`)

	var payload struct{ Result *float64 }
	if response.Code != http.StatusOK || json.Unmarshal(response.Body.Bytes(), &payload) != nil ||
		payload.Result == nil || *payload.Result != 5 {
		t.Fatalf("response = %d %s; want 200 with result 5", response.Code, response.Body)
	}
	if got := response.Header().Get("Content-Type"); got != "application/json" {
		t.Fatalf("Content-Type = %q; want application/json", got)
	}
}

func TestCalculateEndpointRejectsInvalidRequests(t *testing.T) {
	tests := []struct {
		name string
		body string
	}{
		{"malformed JSON", `{"operation":`},
		{"multiple JSON objects", `{"operation":"add","operands":[1,2]} {}`},
		{"unexpected field", `{"operation":"add","operands":[1,2],"ignore":true}`},
		{"missing operation", `{"operands":[1,2]}`},
		{"unknown operation", `{"operation":"cube","operands":[1,2]}`},
		{"missing operands", `{"operation":"add"}`},
		{"extra operand", `{"operation":"add","operands":[1,2,3]}`},
		{"null operand", `{"operation":"add","operands":[null,2]}`},
		{"string operand", `{"operation":"add","operands":["1",2]}`},
		{"numeric literal out of range", `{"operation":"add","operands":[1e999,2]}`},
		{"result out of range", `{"operation":"multiply","operands":[1e308,2]}`},
		{"oversize body", strings.Repeat(" ", 4096) + `{"operation":"add","operands":[1,2]}`},
	}

	for _, test := range tests {
		t.Run(test.name, func(t *testing.T) {
			response := request(http.MethodPost, test.body)

			var payload struct{ Code, Error string }
			if response.Code != http.StatusBadRequest ||
				response.Header().Get("Content-Type") != "application/json" ||
				json.Unmarshal(response.Body.Bytes(), &payload) != nil || payload.Code != "invalid_request" || payload.Error == "" {
				t.Fatalf("response = %d %s; want 400 with invalid_request and a readable error", response.Code, response.Body)
			}
		})
	}
}

func TestDivisionByZeroReturnsStableCodeAndRecovers(t *testing.T) {
	handler := NewHandler()
	post := func(body string) *httptest.ResponseRecorder {
		t.Helper()
		response := httptest.NewRecorder()
		handler.ServeHTTP(response, httptest.NewRequest(http.MethodPost, "/api/calculate", strings.NewReader(body)))
		return response
	}
	for _, zero := range []string{"0", "-0", "0.0"} {
		t.Run(zero, func(t *testing.T) {
			response := post(`{"operation":"divide","operands":[10,` + zero + `]}`)
			var payload struct{ Code, Error string }
			err := json.Unmarshal(response.Body.Bytes(), &payload)
			if response.Code != http.StatusBadRequest || err != nil || payload.Code != "division_by_zero" || payload.Error == "" {
				t.Fatalf("response = %d %s; want 400 with division_by_zero and a readable error", response.Code, response.Body)
			}
		})
	}
	response := post(`{"operation":"divide","operands":[10,2]}`)
	var payload struct{ Result *float64 }
	err := json.Unmarshal(response.Body.Bytes(), &payload)
	if response.Code != http.StatusOK || err != nil || payload.Result == nil || *payload.Result != 5 {
		t.Fatalf("after rejected requests, response = %d %s; want 200 with result 5", response.Code, response.Body)
	}
}

func TestCalculateEndpointRequiresPost(t *testing.T) {
	response := request(http.MethodGet, "")
	if response.Code != http.StatusMethodNotAllowed || response.Header().Get("Allow") != http.MethodPost {
		t.Fatalf("response = %d %v; want method not allowed with Allow: POST", response.Code, response.Header())
	}
}

func request(method, body string) *httptest.ResponseRecorder {
	response := httptest.NewRecorder()
	NewHandler().ServeHTTP(response, httptest.NewRequest(method, "/api/calculate", strings.NewReader(body)))
	return response
}
