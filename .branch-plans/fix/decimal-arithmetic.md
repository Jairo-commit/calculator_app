# Plan: decimal arithmetic (`fix/decimal-arithmetic`)

## Context
- **Goal:** replace `float64` math with `apd/v3` (34 digits, half-even). Send operands and results as strings. Round once, for display only (15 digits, half-up).
- **Spec:** `/home/desarrollador1/calculator_app/decimal-arithmetic.md`. Its Decisions are settled.
- **Rules:** no code comments (the existing `@ts-expect-error` directive stays) and descriptive names everywhere.
- **Size:** about 25 files in one PR, under the 40-file limit.

I only read code for this plan; I ran nothing. Two points come from reading the apd source rather than from your verified facts. Both have a test below, so write those tests first:
- **Zeros with huge exponents can also cause a 500.** `0e99999` parses, but adding `1e-9999` gives an exponent gap above 100000 and a plain error with no condition. The range check in `Parse` must therefore include zeros.
- **`Power(0.5, -1e30)` gets the wrong message.** apd squares 0.5 until it underflows, and `negateOverflowFlags` only converts overflow to underflow, never the reverse. The user would see "too small" for a huge result. `Power` needs a small guard.

## Additions and deviations from the spec

| Topic | Decision |
|---|---|
| Contexts | Two package-level contexts. The calculation context follows the spec. The display context is precision 15, `RoundHalfUp`, with apd's wide base exponent range, so `9.99…9E+9999` can round to `1e+10000` instead of becoming `Infinity`. |
| `Parse` range | An adjusted exponent outside ±9999 gives `Invalid number`, zeros included. |
| `0^0` | Stays `1`, as an explicit case. |
| Zero results | `finish` returns a fresh `0`, which covers `-0`, `0.000` and `0E-10000`. |
| `result` | Stays `x.String()`, so `6/3` is `2.` plus 33 zeros, and `1/1e11` is `1.000…E-11`, not the spec's `1E-11`. At most about 42 characters, so it always fits the 64-character limit. |
| Handlers | `readOperands` only decodes. A small `parseOperand` handles missing and invalid operands. An extra `secondOperand` on `sqrt`/`percent` is still ignored, as today. |
| Trailing `.` | Stripped from `value`, kept in `text`. |
| Extra files | `backend/go.sum`, `backend/Dockerfile`, `useCalculator.ts`, `CalculatorPanel.sx.test.ts`, `DESIGN.md`. |

## Commit 1: `feat(backend): parse and display decimal numbers`
The old float operations stay in place, so this commit builds and passes alone.

**`backend/go.mod`, `backend/go.sum`**
1. Write the code that imports apd.
2. Run `go get github.com/cockroachdb/apd/v3@v3.2.3`, then `go mod tidy`.
3. Check that apd is a direct dependency, without `// indirect`.

**`backend/Dockerfile`**: `COPY go.mod go.sum ./`

**`backend/operations/operations.go`**: add
```go
const (
	maxOperandLength     = 64
	maxExponent          = 9999
	minExponent          = -9999
	smallestPlainExponent = -7
	largestPlainExponent  = 14
)

var errInvalidNumber = &models.CalculationError{Message: "Invalid number"}
var operandPattern = regexp.MustCompile(`^-?\d+(\.\d+)?([eE][+-]?\d+)?$`)
var displayContext = apd.Context{
	Precision: maxSignificantDigits, Rounding: apd.RoundHalfUp,
	MaxExponent: apd.MaxExponent, MinExponent: apd.MinExponent, Traps: apd.DefaultTraps,
}

func Parse(operandText string) (*apd.Decimal, error)
func Display(value *apd.Decimal) string
func adjustedExponent(value *apd.Decimal) int64
```
- `adjustedExponent` is `int64(value.Exponent) + value.NumDigits() - 1`.
- `Parse` checks in this order: length, regex, `apd.NewFromString` (any error → `errInvalidNumber`), adjusted exponent range.
- `Display` works in this order:
  1. Zero → `"0"`.
  2. Round once with `displayContext` into a new decimal.
  3. `Reduce` to strip trailing zeros.
  4. Compute the adjusted exponent **after** rounding.
  5. Use `Text('f')` for −7…14, otherwise `Text('e')`. The latter already gives `1e+16` and `1.2e-8`.
- `Display` must not change its input.

**`backend/operations/operations_test.go`**: add

`TestParse`
- Accepts: `1e5`, `-0.5`, `1E-11`, `007`, a 64-character number, `1e9999`, `1e-9999`.
- Rejects with `Invalid number`: `abc`, `NaN`, `Infinity`, `+1`, empty, `5.`, `.5`, ` 1`, `1\n`, `1,000`, a 65-character string, `1e10000`, `1e-10000`, `1e100000`, `1e999999`, `1e99999999999`, `0e99999`.

`TestDisplay`

| Input | Expected |
|---|---|
| `123456.12345678949` | `123456.123456789` |
| `1.000000000000005` | `1.00000000000001` (half-even would give `1`) |
| `1234567.50` | `1234567.5` |
| `100000` | `100000` |
| `0.0000001` | `0.0000001` |
| `0.00000001` | `1e-8` |
| `0.00000009999999999999999` | `0.0000001` (rounds across the boundary) |
| `999999999999999.4` | `999999999999999` |
| `999999999999999.5` | `1e+15` |
| `-0.000000000035` | `-3.5e-11` |
| `-0`, `0.000`, `0E-9999` | `0` |
| `9.99999999999999999e9999` | `1e+10000` |

Also assert that `Display` leaves `value.String()` unchanged.

## Commit 2: `fix(backend): calculate in decimal and exchange numbers as strings`
Operations, models and handlers change types together, so they can't be split and still compile.

**`backend/models/operands.go`**: both fields become `*string`.

**`backend/models/result_response.go`**: `Result string` with tag `json:"result"`, and `Display string` with tag `json:"display"`.

**`backend/operations/operations.go`**
- Delete `round`, `maxDecimals`, `largestResult`, the old `finish`, and the `math` and `strconv` imports. Keep every existing error message.
- Signatures:
```go
var calculationContext = apd.Context{Precision: 34, Rounding: apd.RoundHalfEven,
	MaxExponent: maxExponent, MinExponent: minExponent, Traps: apd.DefaultTraps}

func finish(result *apd.Decimal, condition apd.Condition, err error) (*apd.Decimal, error)
func Add(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error)
func Subtract(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error)
func Multiply(firstOperand, secondOperand *apd.Decimal) (*apd.Decimal, error)
func Divide(dividend, divisor *apd.Decimal) (*apd.Decimal, error)
func Power(base, exponent *apd.Decimal) (*apd.Decimal, error)
func Sqrt(value *apd.Decimal) (*apd.Decimal, error)
func Percent(value *apd.Decimal) (*apd.Decimal, error)
```
- `finish` checks in this order. Conditions come **before** `err`:
  1. `Overflow` → `errTooLarge`
  2. `Underflow` or `Subnormal` → `errTooSmall`
  3. `DivisionUndefined` or `InvalidOperation` → `errNotReal`
  4. `err != nil` → return it unchanged (500)
  5. Zero → `apd.New(0, 0)`
  6. Otherwise → `result`
- `Power` checks in this order:
  1. Base zero and `exponent.Sign() < 0` → `errZeroNegPower`
  2. `exponent.IsZero()` → `1` (covers `0^0`)
  3. Call `calculationContext.Pow`
  4. If `exponent.Sign() < 0`, |base| < 1 and `condition.Underflow()` → `errTooLarge`, because such a result is always above 1
  5. Otherwise `finish`. A negative base with a fractional exponent arrives there as `InvalidOperation` → `errNotReal`.
- `Divide` uses `divisor.IsZero()`, which also catches `-0`. `Sqrt` uses `value.Sign() < 0`, so `-0` is allowed.
- Always write into a new decimal, never into an operand.

**`backend/handlers/handlers.go`**
```go
func readOperands(writer http.ResponseWriter, request *http.Request) (models.Operands, bool)
func parseOperand(operandText *string) (*apd.Decimal, error)
func writeResult(writer http.ResponseWriter, result *apd.Decimal, err error)
```
- `readOperands` keeps `MaxBytesReader`, `DisallowUnknownFields` and the trailing-data check. The nil check moves out.
- `parseOperand`: nil → a `CalculationError` with "Enter a number"; otherwise `operations.Parse`.
- Parse errors go through `writeResult(writer, nil, err)`, so its existing switch handles them.
- Success writes `ResultResponse{Result: result.String(), Display: operations.Display(result)}`.

**`backend/operations/operations_test.go`**: table tests on string operands, with a `mustParse(t, operandText)` helper. Compare `Display(result)`.

| Case | Expected display |
|---|---|
| `0.1 + 0.2`; `0.3 − 0.1` | `0.3`; `0.2` |
| `123456.12345678949 + 0` | `123456.123456789` |
| `1 ÷ 100000000000`; `-1 ÷ 1e11` | `1e-11`; `-1e-11` |
| `99999999 × 99999999` | `9.9999998e+15` |
| `999999999999999 + 1`; `+ 0.6` | `1e+15` for both |
| `-999999999999999 − 1` | `-1e+15` |
| `999999999999998 + 1`; `-999999999999998 − 1` | `999999999999999`; `-999999999999999` |
| `1e13 + 0.5`; `7439835882 × 1` | `10000000000000.5`; `7439835882` |
| `1 ÷ 3`; `10 ÷ 3`; `123456789 ÷ 7` | `0.333333333333333`; `3.33333333333333`; `17636684.1428571` |
| `5e-11 + 0`; `4e-11 + 0` | `5e-11`; `4e-11` |
| `percent 15`; `percent 0.000000001` | `0.15`; `1e-11` |
| `√2`; `√9`; `√-0` | `1.4142135623731`; `3`; `0` |
| `2^10`; `0^0`; `5^0`; `-8^3`; `4^0.5` | `1024`; `1`; `1`; `-512`; `2` |
| `1e200 × 1e200`; `10^309` | `1e+400`; `1e+309` (both were "too large") |
| `1 ÷ 3`, then that result `× 3` | `1` |

- **Exact `String()` tests:**
  - `9007199254740993 + 0` → the same digits
  - `99999999 × 99999999` → `9999999800000001`
  - `6 ÷ 3` → `"2." + strings.Repeat("0", 33)`
  - `"0"` for `-0 × 5`, `-1 × 0`, `1 − 1.000`, `0 ÷ 5` and `0e-9999 × 0.1`
- **Error tests:**
  - `1 ÷ 0` and `1 ÷ -0`; `√-1`; `0^-1`; `-8^0.5`
  - Too large: `10^10000`, `1e9999 × 10`, `2^1e30`, `0.5^-1e30`
  - Too small: `10^-10000`, `1e-9999 ÷ 10`, `0.9999999^999999999999999`, `2^-1e30`
- **`TestExtremeOperandsNeverCauseAnUnexpectedError`:** run every operation over all pairs of these operands, and require either no error or a `CalculationError`:
  - `0`, `-0`, `0e9999`, `0e-9999`
  - `1e9999`, `-1e9999`, `1e-9999`, `-1e-9999`
  - `0.5`, `-1`, `1.0000001`, `999999999999999`, and a 64-digit number
- Rename the test "too large just past the float64 limit". The `float64` grep also covers test files.

**`backend/handlers/handlers_test.go`**: keep the 500 test, passing `nil` as the result. Add:
- string operands → 200 with both fields
- JSON number → 400 `Invalid request body`
- `"abc"`, `""` and `"1e100000"` as first operand, and `"abc"` as second → 400 `Invalid number`
- missing first operand, and missing second operand → `Enter a number`
- chaining: send the `result` of 1 ÷ 3 unchanged to multiply by `"3"` → `display` is `"1"`

**`backend/main_test.go`**: use string operands.
- Expected bodies include both fields, e.g. `{"result":"5","display":"5"}`.
- Build the divide, sqrt and percent results with `strings.Repeat`. Expected: `2.` + 33 zeros, `3.` + 33 zeros, `0.15` + 32 zeros. Confirm the sqrt and percent lengths on the first run.
- The oversize, trailing-data and unknown-field cases must use string operands, otherwise they would fail for the wrong reason.

**Check:** `gofmt -l .`, `go vet ./...`, `go test -count=1 ./...`, and the `float64` grep.

## Commit 3: `feat(frontend): format display strings without Number()`
This commit is additive, so the frontend stays green.

**`frontend/src/lib/operations.ts`**: add `formatDisplay(display: string): string`.
1. Match the leading `^-?\d+` and group it with `/\B(?=(\d{3})+$)/g`. The fraction and exponent are never touched.
2. Replace every `-` with `−`.

**`frontend/src/lib/operations.test.ts`**: add

| Input | Expected |
|---|---|
| `1234567.5` | `1,234,567.5` |
| `0.1234567` | `0.1234567` (fraction not grouped) |
| `-999999999999999` | `−999,999,999,999,999` |
| `-999` | `−999` |
| `1e+16` | `1e+16` |
| `-1.2e-8` | `−1.2e−8` |
| `1e-9999` | `1e−9999` (exponent not grouped) |
| `17636684.1428571` | `17,636,684.1428571` |
| `0` | `0` |

**`frontend/src/components/CalculatorPanel/CalculatorPanel.sx.test.ts`**: the "longest result" case becomes `−0.000000123456789012345`, 24 characters. Pass the string's `.length` instead of a fixed number.

**Display width: no style change needed.**
- The longest possible strings are 24 characters (`−0.000000123456789012345`) and 23 (`−1.23456789012345e−9999`).
- `fittedValueSx` already scales by character count. At 24 characters the font is about 16.7px on a 320px phone (240px of content) and about 32px on desktop.
- `e`, `+` and `−` are all in the loaded Roboto Mono font, so the 0.6em width still holds.

## Commit 4: `fix(frontend): send and keep numbers as strings`

| File (under `frontend/src/`) | Change |
|---|---|
| `models/operationCall.ts` | Operands become `string`. |
| `models/apiResponses.ts` | `ResultResponse { result: string; display: string }` |
| `models/calculatorState.ts` | Both `value` fields become `string`. |
| `api/calculate.ts` | Returns `Promise<ResultResponse>`, i.e. `return data`. |
| `hooks/useCalculator.ts` | `onSuccess: (response) => dispatch({ type: "succeeded", request, response })` |
| `lib/operations.ts` | Delete `formatResult` and `numberFormat`, and their tests in `operations.test.ts`. |
| `mocks/handlers.ts` | Convert operands with `Number()` inside `evaluate`. Return `{ result: String(answer), display: String(answer) }`. Compare the divisor after conversion. |

**`lib/calculatorReducer.ts`**
- `initialState.value` is `"0"`.
- The `succeeded` action carries `response: ResultResponse`.
- Add `const operandFrom = (typedText: string) => typedText.replace(/\.$/, "")`. Use it for `value` in both `typeCharacter` and backspace. `text` keeps the dot.
- `applyResult(state, request, { result, display })` sets `value: result` and `text: formatDisplay(display)`. It uses the same pair for `pending` when chaining.
- `MAX_DIGITS` and `MAX_DECIMALS` stay.

**Scientific text on screen: no extra logic needed.**
- Results always set `startsNewNumber: true`, so typing or backspace never edits `1e−11`.
- `pending.text` and `finishedEquation` reuse the formatted text, e.g. `1e−11 ×` and `1e−11 × 2 =`.
- The longest equation is 53 characters, about 445px. It fits on desktop. On phones it wraps at the spaces, as long equations already do.

**Tests**

`lib/calculatorReducer.test.ts`: the `run` helper passes `response: answer`. Add:
- typed `value`:

| Keys | `text` | `value` |
|---|---|---|
| `0.10` | `0.10` | `0.10` |
| `5.` | `5.` | `5` |
| `.` | `0.` | `0` |
| `1.5 Backspace` | `1.` | `1` |
| `1 Backspace` | `0` | `0` |

- `5. +` keeps `5. +` on the pending line, and the request sends `"5"`.
- With a hand-written response `{ result: "0.3333…" (34 digits), display: "0.333333333333333" }`, the next request sends the full `result`. Cover three paths: chaining with an operator, `=` then an operator, and `√` on the result.
- With `{ result: "1.000…E-11", display: "1e-11" }`, the value shows `1e−11`, the pending line shows `1e−11 ×`, and the finished equation shows `1e−11 × 2 =`.
- Backspace on a scientific result changes nothing, and a digit after it starts a new number.

`api/calculate.test.ts`:
- Use string operands. The result becomes `toEqual({ result: "5", display: "5" })`.
- Prettier will break the `@ts-expect-error` object over several lines. The directive must stay directly above the `const`.

`App.test.tsx`:
- Use string request bodies, e.g. `"1000"` and `"1"` after `1,000`.
- Replace the "exponent form" test with a mocked `1e-11` response that shows `1e−11`.

**Check:** `npm test`, `npm run lint`, `npm run format:check`, `npm run build`, and the `Number(` grep.

## Commit 5: `docs: describe decimal arithmetic and the string API`

**`README.md`**
- **API table and curl (lines 34–52):** string operands and both response fields. Copy the real output, including the trailing zeros for divide, sqrt and percent. Add one sentence: send `result` back for the next operation, show `display`.
- **Error table (lines 56–64):**
  - "Too large / too small" now means a magnitude of 1e10000 or more, or a non-zero result below 1e-9999.
  - Add `Invalid number`: not a plain decimal string, over 64 characters, or an exponent outside ±9999.
  - `Invalid request body` also covers a JSON number as operand.
- **New "Precision" section:** 34-digit decimal math, one rounding to 15 digits, scientific notation below 1e-7 or from 1e15 up, and why floats aren't used.
- **Design decisions:**
  - "Go standard library only" becomes "one backend dependency": `net/http` for routing, `apd` for decimals.
  - Rewrite "Exact numbers or an error" for the new rules.
- **Coverage table (lines 81–82):** update with real numbers from the coverage commands.

**`DESIGN.md`**
- Lines 37, 38 and 40: string shapes and `display`.
- Line 43: add `Result is too small to display` and `Invalid number`.
- Line 45: the 15-digit and scientific notation rule.
- Line 67: standard library plus `apd`.

## Acceptance criteria

| "Done when" | Covered by |
|---|---|
| `go test ./...` passes | Commits 1–2, run locally (the spec allows this alternative) |
| `npm test`, `lint`, `format:check` pass | Commits 3–4, run locally with Node 26, plus `build` |
| `float64` grep is empty | Commit 2, including the renamed test |
| `Number(` grep shows only the mock | Commit 4 |
| Browser: `0.1 + 0.2`, `1 ÷ 3 × 3`, `1 ÷ 1e11`, `99999999 × 99999999` | Go tests, the handler chaining test, reducer tests, and a final manual check |

**Left out:** running these through `docker compose`, because there is no Docker here. The Dockerfile change can't be tested locally. Someone should run `docker compose up -d --build` before merging, and the PR should say so.

**Manual check without Docker:** Vite proxies to `http://backend:8080`, which doesn't resolve here. Run the backend with `go run .`, and start Vite with a throwaway config in the scratchpad that proxies `/api` to `http://localhost:8080`. Don't change the repo's `vite.config.ts`. Also check `5. + 1 =`, and a 24-character result at 320px width.

**Out of scope, as in the spec:** `±` key, memory, history, `(-8)^(1/3)`, layout changes.

## Risks
- **Breaking API:** between commits 2 and 4 the app doesn't work end to end, although each layer's tests pass. Keep everything in one PR.
- **Stale Docker image:** without a rebuild, the backend container downloads apd when it starts. Mention `--build` in the PR.
- **Extreme powers:** exponents far beyond what can be typed (about 1e30, with a base almost equal to 1) can lose displayed digits inside apd. Only direct API calls can reach this, so I left it.

## PR
One PR. The description lists the three original problems (double rounding, refused results, precision lost in JSON) and how each is fixed. `decimal-arithmetic.md` is untracked, so don't commit it unless the user asks. Earlier plans are tracked under `.branch-plans/`, so `.branch-plans/fix/decimal-arithmetic.md` matches that convention for this one.

## Questions for the user
None are blocking.

### Critical Files for Implementation
- /home/desarrollador1/calculator_app/backend/operations/operations.go
- /home/desarrollador1/calculator_app/backend/handlers/handlers.go
- /home/desarrollador1/calculator_app/backend/operations/operations_test.go
- /home/desarrollador1/calculator_app/frontend/src/lib/calculatorReducer.ts
- /home/desarrollador1/calculator_app/frontend/src/lib/operations.ts
