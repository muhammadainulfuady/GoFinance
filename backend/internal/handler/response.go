package handler

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

const maxJSONBodyBytes = 1 << 20 // 1 MB

// APIResponse is the standard 4-field JSON envelope for all API responses.
type APIResponse struct {
	Code    int    `json:"code"`
	Status  string `json:"status"`
	Message string `json:"message"`
	Data    any    `json:"data"`
}

// WriteSuccess writes a standardized success JSON response with status "OK".
func WriteSuccess(w http.ResponseWriter, code int, message string, data any) {
	writeJSON(w, code, APIResponse{
		Code:    code,
		Status:  "OK",
		Message: message,
		Data:    data,
	})
}

// WriteError writes a standardized error JSON response with status "error".
func WriteError(w http.ResponseWriter, code int, message string, data any) {
	writeJSON(w, code, APIResponse{
		Code:    code,
		Status:  "error",
		Message: message,
		Data:    data,
	})
}

// ErrorData builds a structured error payload for actionable errors such as VALIDATION_ERROR or INSUFFICIENT_ALLOWANCE.
func ErrorData(errorCode string, details any) map[string]any {
	payload := map[string]any{
		"error_code": errorCode,
	}
	if details != nil {
		payload["details"] = details
	}
	return payload
}

// DecodeJSON decodes a single JSON object from r.Body and rejects unknown fields or trailing garbage.
func DecodeJSON(r *http.Request, dst any) error {
	if r.Body == nil {
		return errors.New("request body is empty")
	}

	limited := io.LimitReader(r.Body, maxJSONBodyBytes+1)
	dec := json.NewDecoder(limited)
	dec.DisallowUnknownFields()

	if err := dec.Decode(dst); err != nil {
		if errors.Is(err, io.EOF) {
			return errors.New("request body is empty")
		}
		return fmt.Errorf("invalid json payload: %w", err)
	}

	// Ensure there is no extra trailing token after the JSON value.
	var extra any
	if err := dec.Decode(&extra); err != io.EOF {
		return errors.New("request body must contain a single JSON object")
	}

	return nil
}

func writeJSON(w http.ResponseWriter, code int, payload APIResponse) {
	w.Header().Set("Content-Type", "application/json; charset=utf-8")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(payload)
}
