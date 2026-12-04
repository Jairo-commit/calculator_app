package handlers

import (
	"encoding/json"
	"errors"
	"io"
	"net/http"

	"github.com/cockroachdb/apd/v3"

	"calculator_app/backend/models"
	"calculator_app/backend/operations"
)

func Add(writer http.ResponseWriter, request *http.Request) {
	handleTwoOperands(writer, request, operations.Add)
}

func Subtract(writer http.ResponseWriter, request *http.Request) {
	handleTwoOperands(writer, request, operations.Subtract)
}

func Multiply(writer http.ResponseWriter, request *http.Request) {
	handleTwoOperands(writer, request, operations.Multiply)
}

func Divide(writer http.ResponseWriter, request *http.Request) {
	handleTwoOperands(writer, request, operations.Divide)
}

func Power(writer http.ResponseWriter, request *http.Request) {
	handleTwoOperands(writer, request, operations.Power)
}

func Sqrt(writer http.ResponseWriter, request *http.Request) {
	handleOneOperand(writer, request, operations.Sqrt)
}

func Percent(writer http.ResponseWriter, request *http.Request) {
	handleOneOperand(writer, request, operations.Percent)
}

var errMissingOperand = &models.CalculationError{Message: "Enter a number"}

func handleTwoOperands(writer http.ResponseWriter, request *http.Request, operation func(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error)) {
	requestBody, decoded := readOperands(writer, request)
	if !decoded {
		return
	}
	firstOperand, err := parseOperand(requestBody.FirstOperand)
	if err != nil {
		writeResult(writer, nil, err)
		return
	}
	secondOperand, err := parseOperand(requestBody.SecondOperand)
	if err != nil {
		writeResult(writer, nil, err)
		return
	}
	result, err := operation(firstOperand, secondOperand)
	writeResult(writer, result, err)
}

func handleOneOperand(writer http.ResponseWriter, request *http.Request, operation func(value *apd.Decimal) (*apd.Decimal, error)) {
	requestBody, decoded := readOperands(writer, request)
	if !decoded {
		return
	}
	value, err := parseOperand(requestBody.FirstOperand)
	if err != nil {
		writeResult(writer, nil, err)
		return
	}
	result, err := operation(value)
	writeResult(writer, result, err)
}

func readOperands(writer http.ResponseWriter, request *http.Request) (models.Operands, bool) {
	var requestBody models.Operands
	decoder := json.NewDecoder(http.MaxBytesReader(writer, request.Body, 1<<10))
	decoder.DisallowUnknownFields()
	if err := decoder.Decode(&requestBody); err != nil || decoder.Decode(&struct{}{}) != io.EOF {
		writeError(writer, http.StatusBadRequest, "Invalid request body")
		return requestBody, false
	}
	return requestBody, true
}

func parseOperand(operandText *string) (*apd.Decimal, error) {
	if operandText == nil {
		return nil, errMissingOperand
	}
	return operations.Parse(*operandText)
}

func writeResult(writer http.ResponseWriter, result *apd.Decimal, err error) {
	var calculationError *models.CalculationError
	switch {
	case errors.As(err, &calculationError):
		writeError(writer, http.StatusBadRequest, calculationError.Message)
	case err != nil:
		writeError(writer, http.StatusInternalServerError, "Internal server error")
	default:
		writeJSON(writer, http.StatusOK, models.ResultResponse{Result: result.String(), Display: operations.Display(result)})
	}
}

func writeError(writer http.ResponseWriter, status int, message string) {
	writeJSON(writer, status, models.ErrorResponse{Error: message})
}

func writeJSON[Body models.ResultResponse | models.ErrorResponse](writer http.ResponseWriter, status int, body Body) {
	writer.Header().Set("Content-Type", "application/json")
	writer.WriteHeader(status)
	_ = json.NewEncoder(writer).Encode(body)
}
