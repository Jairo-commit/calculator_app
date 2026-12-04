package operations

import (
	"regexp"

	"github.com/cockroachdb/apd/v3"

	"calculator_app/backend/models"
)

var (
	errDivZero      = &models.CalculationError{Message: "Can’t divide by zero"}
	errSqrtNegative = &models.CalculationError{Message: "Can’t take the square root of a negative number"}
	errZeroNegPower = &models.CalculationError{Message: "Can’t raise 0 to a negative power"}
	errNotReal      = &models.CalculationError{Message: "Result isn’t a real number"}
	errTooLarge     = &models.CalculationError{Message: "Result is too large to display"}
	errTooSmall     = &models.CalculationError{Message: "Result is too small to display"}
)

const (
	maxSignificantDigits  = 15
	calculationPrecision  = 34
	maxOperandLength      = 64
	maxExponent           = 9999
	minExponent           = -9999
	smallestPlainExponent = -7
	largestPlainExponent  = 14
)

var (
	errInvalidNumber   = &models.CalculationError{Message: "Invalid number"}
	operandPattern     = regexp.MustCompile(`^-?\d+(\.\d+)?([eE][+-]?\d+)?$`)
	calculationContext = apd.Context{
		Precision:   calculationPrecision,
		Rounding:    apd.RoundHalfEven,
		MaxExponent: maxExponent,
		MinExponent: minExponent,
		Traps:       apd.DefaultTraps,
	}
	displayContext = apd.Context{
		Precision:   maxSignificantDigits,
		Rounding:    apd.RoundHalfUp,
		MaxExponent: apd.MaxExponent,
		MinExponent: apd.MinExponent,
		Traps:       apd.DefaultTraps,
	}
)

func Parse(operandText string) (*apd.Decimal, error) {
	if len(operandText) > maxOperandLength || !operandPattern.MatchString(operandText) {
		return nil, errInvalidNumber
	}
	operand, _, err := apd.NewFromString(operandText)
	if err != nil {
		return nil, errInvalidNumber
	}
	if exponent := adjustedExponent(operand); exponent > maxExponent || exponent < minExponent {
		return nil, errInvalidNumber
	}
	return operand, nil
}

func Display(value *apd.Decimal) string {
	if value.IsZero() {
		return "0"
	}
	var rounded apd.Decimal
	if _, err := displayContext.Round(&rounded, value); err != nil {
		return value.String()
	}
	rounded.Reduce(&rounded)
	exponent := adjustedExponent(&rounded)
	if exponent >= smallestPlainExponent && exponent <= largestPlainExponent {
		return rounded.Text('f')
	}
	return rounded.Text('e')
}

func adjustedExponent(value *apd.Decimal) int64 {
	return int64(value.Exponent) + value.NumDigits() - 1
}

func finish(result *apd.Decimal, condition apd.Condition, err error) (*apd.Decimal, error) {
	switch {
	case condition.Overflow():
		return nil, errTooLarge
	case condition.Underflow() || condition.Subnormal():
		return nil, errTooSmall
	case condition.DivisionUndefined() || condition.InvalidOperation():
		return nil, errNotReal
	case err != nil:
		return nil, err
	case result.IsZero():
		return apd.New(0, 0), nil
	}
	return result, nil
}

func Add(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error) {
	result := new(apd.Decimal)
	condition, err := calculationContext.Add(result, firstOperand, secondOperand)
	return finish(result, condition, err)
}

func Subtract(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error) {
	result := new(apd.Decimal)
	condition, err := calculationContext.Sub(result, firstOperand, secondOperand)
	return finish(result, condition, err)
}

func Multiply(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error) {
	result := new(apd.Decimal)
	condition, err := calculationContext.Mul(result, firstOperand, secondOperand)
	return finish(result, condition, err)
}

func Divide(dividend, divisor *apd.Decimal) (*apd.Decimal, error) {
	if divisor.IsZero() {
		return nil, errDivZero
	}
	result := new(apd.Decimal)
	condition, err := calculationContext.Quo(result, dividend, divisor)
	return finish(result, condition, err)
}

func Power(base, exponent *apd.Decimal) (*apd.Decimal, error) {
	if base.IsZero() && exponent.Sign() < 0 {
		return nil, errZeroNegPower
	}
	if exponent.IsZero() {
		return apd.New(1, 0), nil
	}
	result := new(apd.Decimal)
	condition, err := calculationContext.Pow(result, base, exponent)
	if exponent.Sign() < 0 && condition.Underflow() && new(apd.Decimal).Abs(base).Cmp(apd.New(1, 0)) < 0 {
		return nil, errTooLarge
	}
	return finish(result, condition, err)
}

func Sqrt(value *apd.Decimal) (*apd.Decimal, error) {
	if value.Sign() < 0 {
		return nil, errSqrtNegative
	}
	result := new(apd.Decimal)
	condition, err := calculationContext.Sqrt(result, value)
	return finish(result, condition, err)
}

func Percent(value *apd.Decimal) (*apd.Decimal, error) {
	result := new(apd.Decimal)
	condition, err := calculationContext.Quo(result, value, apd.New(100, 0))
	return finish(result, condition, err)
}
