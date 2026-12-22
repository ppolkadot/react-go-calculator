package api

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"calculator/internal/calculator"
)

type calculationRequest struct {
	Operation string     `json:"operation"`
	Operands  []*float64 `json:"operands"`
}

type calculationResponse struct {
	Result float64 `json:"result"`
}

type errorResponse struct {
	Code  string `json:"code"`
	Error string `json:"error"`
}

func NewHandler() http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("/api/calculate", calculate)
	return mux
}

func calculate(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		w.Header().Set("Allow", http.MethodPost)
		writeJSON(w, http.StatusMethodNotAllowed, errorResponse{Code: "method_not_allowed", Error: "Use POST to calculate a result."})
		return
	}
	decoder := json.NewDecoder(http.MaxBytesReader(w, r.Body, 4096))
	decoder.DisallowUnknownFields()
	var request calculationRequest
	if err := decoder.Decode(&request); err != nil || decoder.Decode(new(json.RawMessage)) != io.EOF {
		writeJSON(w, http.StatusBadRequest, errorResponse{Code: "invalid_request", Error: "Send one JSON object with an operation and numeric operands."})
		return
	}

	if len(request.Operands) != 2 {
		writeJSON(w, http.StatusBadRequest, errorResponse{Code: "invalid_request", Error: "enter exactly two numbers"})
		return
	}
	var operands [2]float64
	for i, operand := range request.Operands {
		if operand == nil {
			writeJSON(w, http.StatusBadRequest, errorResponse{Code: "invalid_request", Error: "both operands must be finite numbers"})
			return
		}
		operands[i] = *operand
	}
	result, err := calculator.Calculate(request.Operation, operands[:])
	if err != nil {
		code := "invalid_request"
		if errors.Is(err, calculator.ErrDivisionByZero) {
			code = "division_by_zero"
		}
		writeJSON(w, http.StatusBadRequest, errorResponse{Code: code, Error: err.Error()})
		return
	}
	writeJSON(w, http.StatusOK, calculationResponse{Result: result})
}

func writeJSON(w http.ResponseWriter, status int, payload any) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(status)
	_ = json.NewEncoder(w).Encode(payload)
}
