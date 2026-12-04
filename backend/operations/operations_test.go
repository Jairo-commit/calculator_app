package operations

import (
	"errors"
	"strings"
	"testing"

	"github.com/cockroachdb/apd/v3"

	"calculator_app/backend/models"
)

type operation func(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error)

func unary(singleOperandOperation func(value *apd.Decimal) (*apd.Decimal, error)) operation {
	return func(firstOperand, _ *apd.Decimal) (*apd.Decimal, error) {
		return singleOperandOperation(firstOperand)
	}
}

func mustParse(t *testing.T, operandText string) *apd.Decimal {
	t.Helper()
	operand, err := Parse(operandText)
	if err != nil {
		t.Fatalf("Parse(%q) returned %v", operandText, err)
	}
	return operand
}

func calculate(t *testing.T, calculation operation, firstOperandText, secondOperandText string) (*apd.Decimal, error) {
	t.Helper()
	secondOperand := apd.New(0, 0)
	if secondOperandText != "" {
		secondOperand = mustParse(t, secondOperandText)
	}
	return calculation(mustParse(t, firstOperandText), secondOperand)
}

func TestResults(t *testing.T) {
	tests := []struct {
		name                                string
		calculation                         operation
		firstOperandText, secondOperandText string
		wantDisplay                         string
	}{
		{"float noise", Add, "0.1", "0.2", "0.3"},
		{"subtraction noise", Subtract, "0.3", "0.1", "0.2"},
		{"single rounding to 15 digits", Add, "123456.12345678949", "0", "123456.123456789"},
		{"small result in scientific notation", Divide, "1", "100000000000", "1e-11"},
		{"small negative result in scientific notation", Divide, "-1", "1e11", "-1e-11"},
		{"large product in scientific notation", Multiply, "99999999", "99999999", "9.9999998e+15"},
		{"sum past 15 digits", Add, "999999999999999", "1", "1e+15"},
		{"sum rounding up past 15 digits", Add, "999999999999999", "0.6", "1e+15"},
		{"negative sum past 15 digits", Subtract, "-999999999999999", "1", "-1e+15"},
		{"reaches the largest plain result", Add, "999999999999998", "1", "999999999999999"},
		{"reaches the most negative plain result", Subtract, "-999999999999998", "1", "-999999999999999"},
		{"keeps a fraction that fits in 15 digits", Add, "1e13", "0.5", "10000000000000.5"},
		{"integers above 1e9 stay exact", Multiply, "7439835882", "1", "7439835882"},
		{"one third", Divide, "1", "3", "0.333333333333333"},
		{"ten thirds", Divide, "10", "3", "3.33333333333333"},
		{"rounds to 15 significant digits", Divide, "123456789", "7", "17636684.1428571"},
		{"tiny positive value is kept rather than rejected or rounded to zero", Add, "5e-11", "0", "5e-11"},
		{"smaller tiny positive value is kept rather than rejected or rounded to zero", Add, "4e-11", "0", "4e-11"},
		{"percent", unary(Percent), "15", "", "0.15"},
		{"percent of a tiny number", unary(Percent), "0.000000001", "", "1e-11"},
		{"sqrt of two", unary(Sqrt), "2", "", "1.4142135623731"},
		{"sqrt of nine", unary(Sqrt), "9", "", "3"},
		{"sqrt of negative zero", unary(Sqrt), "-0", "", "0"},
		{"power", Power, "2", "10", "1024"},
		{"zero to the zero", Power, "0", "0", "1"},
		{"anything to the zero", Power, "5", "0", "1"},
		{"negative base with an integer exponent", Power, "-8", "3", "-512"},
		{"fractional exponent", Power, "4", "0.5", "2"},
		{"product beyond the old largest result", Multiply, "1e200", "1e200", "1e+400"},
		{"power beyond the old largest result", Power, "10", "309", "1e+309"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := calculate(t, testCase.calculation, testCase.firstOperandText, testCase.secondOperandText)
			if err != nil {
				t.Fatalf("returned %v", err)
			}
			if got := Display(result); got != testCase.wantDisplay {
				t.Errorf("display %q; want %q", got, testCase.wantDisplay)
			}
		})
	}
}

func TestChainingUsesTheFullPrecisionResult(t *testing.T) {
	oneThird, err := calculate(t, Divide, "1", "3")
	if err != nil {
		t.Fatal(err)
	}
	product, err := Multiply(oneThird, mustParse(t, "3"))
	if err != nil {
		t.Fatal(err)
	}
	if got := Display(product); got != "1" {
		t.Errorf("display %q; want 1", got)
	}
}

func TestExactResultStrings(t *testing.T) {
	tests := []struct {
		name                                string
		calculation                         operation
		firstOperandText, secondOperandText string
		want                                string
	}{
		{"integers above 2^53", Add, "9007199254740993", "0", "9007199254740993"},
		{"exact product", Multiply, "99999999", "99999999", "9999999800000001"},
		{"quotient keeps 34 digits", Divide, "6", "3", "2." + strings.Repeat("0", 33)},
		{"negative zero times five", Multiply, "-0", "5", "0"},
		{"negative one times zero", Multiply, "-1", "0", "0"},
		{"difference of equal values", Subtract, "1", "1.000", "0"},
		{"zero divided by five", Divide, "0", "5", "0"},
		{"zero with a tiny exponent", Multiply, "0e-9999", "0.1", "0"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			result, err := calculate(t, testCase.calculation, testCase.firstOperandText, testCase.secondOperandText)
			if err != nil {
				t.Fatalf("returned %v", err)
			}
			if got := result.String(); got != testCase.want {
				t.Errorf("result %q; want %q", got, testCase.want)
			}
		})
	}
}

func TestErrors(t *testing.T) {
	tests := []struct {
		name                                string
		calculation                         operation
		firstOperandText, secondOperandText string
		want                                string
	}{
		{"divide by zero", Divide, "1", "0", "Can’t divide by zero"},
		{"divide by negative zero", Divide, "1", "-0", "Can’t divide by zero"},
		{"sqrt negative", unary(Sqrt), "-1", "", "Can’t take the square root of a negative number"},
		{"zero to negative power", Power, "0", "-1", "Can’t raise 0 to a negative power"},
		{"negative zero to negative power", Power, "-0", "-1", "Can’t raise 0 to a negative power"},
		{"not real", Power, "-8", "0.5", "Result isn’t a real number"},
		{"too large power", Power, "10", "10000", "Result is too large to display"},
		{"too large product", Multiply, "1e9999", "10", "Result is too large to display"},
		{"too large huge exponent", Power, "2", "1e30", "Result is too large to display"},
		{"too large from a base below one", Power, "0.5", "-1e30", "Result is too large to display"},
		{"too small power", Power, "10", "-10000", "Result is too small to display"},
		{"too small quotient", Divide, "1e-9999", "10", "Result is too small to display"},
		{"too small from a base near one", Power, "0.9999999", "999999999999999", "Result is too small to display"},
		{"too small from a negative exponent", Power, "2", "-1e30", "Result is too small to display"},
	}
	for _, testCase := range tests {
		t.Run(testCase.name, func(t *testing.T) {
			_, err := calculate(t, testCase.calculation, testCase.firstOperandText, testCase.secondOperandText)
			var calculationError *models.CalculationError
			if !errors.As(err, &calculationError) || calculationError.Message != testCase.want {
				t.Errorf("got %v; want %q", err, testCase.want)
			}
		})
	}
}

func TestFinishReturnsAnErrorWithoutAConditionUnchanged(t *testing.T) {
	underlyingError := errors.New("unexpected arithmetic failure")
	result, err := finish(apd.New(1, 0), 0, underlyingError)
	if result != nil {
		t.Errorf("got result %v; want nil", result)
	}
	if !errors.Is(err, underlyingError) {
		t.Errorf("got %v; want %v", err, underlyingError)
	}
	var calculationError *models.CalculationError
	if errors.As(err, &calculationError) {
		t.Errorf("got CalculationError %v; want an unexpected error", calculationError)
	}
}

func TestExtremeOperandsNeverCauseAnUnexpectedError(t *testing.T) {
	operandTexts := []string{
		"0", "-0", "0e9999", "0e-9999",
		"1e9999", "-1e9999", "1e-9999", "-1e-9999",
		"0.5", "-1", "1.0000001", "999999999999999", strings.Repeat("9", 64),
	}
	operations := map[string]operation{
		"add": Add, "subtract": Subtract, "multiply": Multiply, "divide": Divide, "power": Power,
		"sqrt": unary(Sqrt), "percent": unary(Percent),
	}
	for operationName, calculation := range operations {
		for _, firstOperandText := range operandTexts {
			for _, secondOperandText := range operandTexts {
				_, err := calculation(mustParse(t, firstOperandText), mustParse(t, secondOperandText))
				var calculationError *models.CalculationError
				if err != nil && !errors.As(err, &calculationError) {
					t.Errorf("%s(%s, %s) returned %v", operationName, firstOperandText, secondOperandText, err)
				}
			}
		}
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
