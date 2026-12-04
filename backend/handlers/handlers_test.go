package handlers

import (
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"calculator_app/backend/models"
)

func postTo(handler http.HandlerFunc, body string) *httptest.ResponseRecorder {
	recorder := httptest.NewRecorder()
	handler(recorder, httptest.NewRequest(http.MethodPost, "/", strings.NewReader(body)))
	return recorder
}

func TestUnexpectedErrorsBecome500(t *testing.T) {
	recorder := httptest.NewRecorder()
	writeResult(recorder, nil, errors.New("db down"))
	if recorder.Code != 500 {
		t.Fatalf("status %d, want 500", recorder.Code)
	}
	if body := strings.TrimSpace(recorder.Body.String()); body != `{"error":"Internal server error"}` {
		t.Errorf("body %s", body)
	}
}

func TestStringOperandsReturnResultAndDisplay(t *testing.T) {
	recorder := postTo(Add, `{"firstOperand":"0.1","secondOperand":"0.2"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", recorder.Code)
	}
	if body := strings.TrimSpace(recorder.Body.String()); body != `{"result":"0.3","display":"0.3"}` {
		t.Errorf("body %s", body)
	}
}

func TestSingleOperandOperationIgnoresTheSecondOperand(t *testing.T) {
	recorder := postTo(Sqrt, `{"firstOperand":"9","secondOperand":"abc"}`)
	if recorder.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", recorder.Code)
	}
	var response struct {
		Display string `json:"display"`
	}
	if err := json.Unmarshal(recorder.Body.Bytes(), &response); err != nil {
		t.Fatalf("body %s: %v", recorder.Body.String(), err)
	}
	if response.Display != "3" {
		t.Errorf("display %q, want %q", response.Display, "3")
	}
}

func TestRejectedRequests(t *testing.T) {
	tests := []struct {
		name    string
		handler http.HandlerFunc
		body    string
		want    string
	}{
		{"JSON number operand", Add, `{"firstOperand":1,"secondOperand":"2"}`, "Invalid request body"},
		{"non-numeric first operand", Add, `{"firstOperand":"abc","secondOperand":"1"}`, "Invalid number"},
		{"empty first operand", Add, `{"firstOperand":"","secondOperand":"1"}`, "Invalid number"},
		{"exponent out of range", Add, `{"firstOperand":"1e100000","secondOperand":"1"}`, "Invalid number"},
		{"non-numeric second operand", Add, `{"firstOperand":"1","secondOperand":"abc"}`, "Invalid number"},
		{"non-numeric operand for a single operand operation", Sqrt, `{"firstOperand":"abc"}`, "Invalid number"},
		{"missing first operand", Add, `{"secondOperand":"1"}`, "Enter a number"},
		{"missing second operand", Add, `{"firstOperand":"1"}`, "Enter a number"},
		{"missing operand for a single operand operation", Sqrt, `{}`, "Enter a number"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			recorder := postTo(testCase.handler, testCase.body)
			if recorder.Code != http.StatusBadRequest {
				t.Fatalf("status %d, want 400", recorder.Code)
			}
			want := `{"error":"` + testCase.want + `"}`
			if body := strings.TrimSpace(recorder.Body.String()); body != want {
				t.Errorf("body %s, want %s", body, want)
			}
		})
	}
}

func TestChainingTheReturnedResultKeepsFullPrecision(t *testing.T) {
	quotient := postTo(Divide, `{"firstOperand":"1","secondOperand":"3"}`)
	if quotient.Code != http.StatusOK {
		t.Fatalf("status %d, want 200", quotient.Code)
	}
	var quotientBody models.ResultResponse
	if err := json.Unmarshal(quotient.Body.Bytes(), &quotientBody); err != nil {
		t.Fatal(err)
	}
	product := postTo(Multiply, `{"firstOperand":"`+quotientBody.Result+`","secondOperand":"3"}`)
	if body := strings.TrimSpace(product.Body.String()); !strings.Contains(body, `"display":"1"`) {
		t.Errorf("body %s, want display 1", body)
	}
}
