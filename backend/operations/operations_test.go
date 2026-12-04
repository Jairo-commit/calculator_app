package operations

import (
	"errors"
	"math"
	"strings"
	"testing"

	"calculator_app/backend/models"
)

func TestResults(t *testing.T) {
	tests := []struct {
		name string
		got  func() (float64, error)
		want float64
	}{
		{"float noise", func() (float64, error) { return Add(0.1, 0.2) }, 0.3},
		{"negative zero", func() (float64, error) { return Multiply(-1, 0) }, 0},
		{"power", func() (float64, error) { return Power(2, 10) }, 1024},
		{"sqrt", func() (float64, error) { return Sqrt(9) }, 3},
		{"percent", func() (float64, error) { return Percent(15) }, 0.15},
		{"keeps a fraction that fits in 15 digits", func() (float64, error) { return Add(1e13, 0.5) }, 10000000000000.5},
		{"integers above 1e9 stay exact", func() (float64, error) { return Multiply(7439835882, 1) }, 7439835882},
		{"rounds to 10 decimals", func() (float64, error) { return Divide(1, 3) }, 0.3333333333},
		{"rounds 0.00000000005 up to the smallest result above zero", func() (float64, error) { return Add(5e-11, 0) }, 1e-10},
		{"reaches the largest result exactly", func() (float64, error) { return Add(999999999999998, 1) }, 999999999999999},
		{"reaches the most negative result exactly", func() (float64, error) { return Subtract(-999999999999998, 1) }, -999999999999999},
		{"rounds to 15 significant digits", func() (float64, error) { return Divide(123456789, 7) }, 17636684.1428571},
		{"keeps 10 decimals when they fit in 15 digits", func() (float64, error) { return Divide(10, 3) }, 3.3333333333},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			got, err := testCase.got()
			if err != nil || got != testCase.want || (got == 0 && math.Signbit(got)) {
				t.Errorf("got %v, %v; want %v", got, err, testCase.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name string
		got  func() (float64, error)
		want string
	}{
		{"divide by zero", func() (float64, error) { return Divide(1, 0) }, "Can’t divide by zero"},
		{"sqrt negative", func() (float64, error) { return Sqrt(-1) }, "Can’t take the square root of a negative number"},
		{"zero to negative power", func() (float64, error) { return Power(0, -1) }, "Can’t raise 0 to a negative power"},
		{"not real", func() (float64, error) { return Power(-8, 0.5) }, "Result isn’t a real number"},
		{"too large", func() (float64, error) { return Multiply(1e200, 1e200) }, "Result is too large to display"},
		{"too large just past the float64 limit", func() (float64, error) { return Power(10, 309) }, "Result is too large to display"},
		{"too large past 15 digits", func() (float64, error) { return Add(999999999999999, 1) }, "Result is too large to display"},
		{"too large when the exact result needs 16 digits", func() (float64, error) { return Multiply(99999999, 99999999) }, "Result is too large to display"},
		{"too large below -999999999999999", func() (float64, error) { return Subtract(-999999999999999, 1) }, "Result is too large to display"},
		{"too large once rounding reaches 16 digits", func() (float64, error) { return Add(999999999999999, 0.6) }, "Result is too large to display"},
		{"too small to show in 10 decimals", func() (float64, error) { return Add(4e-11, 0) }, "Result is too small to display"},
		{"too small from a percent", func() (float64, error) { return Percent(0.000000001) }, "Result is too small to display"},
		{"too small negative", func() (float64, error) { return Divide(-1, 1e11) }, "Result is too small to display"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := testCase.got()
			var calculationError *models.CalculationError
			if !errors.As(err, &calculationError) || calculationError.Message != testCase.want {
				t.Errorf("got %v; want %q", err, testCase.want)
			}
		})
	}
}

func TestParseAccepts(t *testing.T) {
	tests := []string{"1e5", "-0.5", "1E-11", "007", strings.Repeat("1", 64), "1e9999", "1e-9999", "0e9999", "0e-9999"}
	for _, operandText := range tests {
		t.Run(operandText, func(t *testing.T) {
			if _, err := Parse(operandText); err != nil {
				t.Errorf("Parse(%q) returned %v", operandText, err)
			}
		})
	}
}

func TestParseRejects(t *testing.T) {
	tests := []string{
		"abc", "NaN", "Infinity", "+1", "", "5.", ".5", " 1", "1\n", "1,000",
		strings.Repeat("1", 65), "1e10000", "1e-10000", "1e100000", "1e999999", "1e99999999999", "0e99999",
	}
	for _, operandText := range tests {
		t.Run(operandText, func(t *testing.T) {
			operand, err := Parse(operandText)
			var calculationError *models.CalculationError
			if !errors.As(err, &calculationError) || calculationError.Message != "Invalid number" || operand != nil {
				t.Errorf("Parse(%q) returned %v, %v; want Invalid number", operandText, operand, err)
			}
		})
	}
}

func TestDisplay(t *testing.T) {
	tests := []struct{ operandText, want string }{
		{"123456.12345678949", "123456.123456789"},
		{"1.000000000000005", "1.00000000000001"},
		{"1234567.50", "1234567.5"},
		{"100000", "100000"},
		{"0.0000001", "0.0000001"},
		{"0.00000001", "1e-8"},
		{"0.00000009999999999999999", "0.0000001"},
		{"999999999999999.4", "999999999999999"},
		{"999999999999999.5", "1e+15"},
		{"-0.000000000035", "-3.5e-11"},
		{"-0", "0"},
		{"0.000", "0"},
		{"0E-9999", "0"},
		{"9.99999999999999999e9999", "1e+10000"},
	}
	for _, testCase := range tests {
		t.Run(testCase.operandText, func(t *testing.T) {
			operand, err := Parse(testCase.operandText)
			if err != nil {
				t.Fatalf("Parse(%q) returned %v", testCase.operandText, err)
			}
			before := operand.String()
			if got := Display(operand); got != testCase.want {
				t.Errorf("Display(%q) = %q; want %q", testCase.operandText, got, testCase.want)
			}
			if after := operand.String(); after != before {
				t.Errorf("Display changed its input from %q to %q", before, after)
			}
		})
	}
}
