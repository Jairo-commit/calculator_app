import { describe, expect, it } from "vitest";
import { evaluate } from "../mocks/handlers";
import type { ResultResponse } from "../models/apiResponses";
import type { CalculatorState } from "../models/calculatorState";
import type { KeyId } from "../models/key";
import { keyIdFor } from "./keys";
import {
  displayOf,
  initialState,
  reducer,
  requestFor,
} from "./calculatorReducer";

function run(
  keys: string,
  from: CalculatorState = initialState,
): CalculatorState {
  let state = from;
  for (const token of keys.split(" ")) {
    for (const keyName of keyIdFor(token) ? [token] : [...token]) {
      const id = keyIdFor(keyName)!;
      const request = requestFor(state, id);
      if (!request) {
        state = reducer(state, { type: "key", id });
        continue;
      }
      const answer = evaluate(request.operationCall);
      state = reducer(
        state,
        "error" in answer
          ? { type: "rejected", message: answer.error }
          : { type: "succeeded", request, response: answer },
      );
    }
  }
  return state;
}

function answerWith(
  state: CalculatorState,
  triggerKey: KeyId,
  response: ResultResponse,
): CalculatorState {
  const request = requestFor(state, triggerKey)!;
  return reducer(state, { type: "succeeded", request, response });
}

const oneThird: ResultResponse = {
  result: `0.${"3".repeat(34)}`,
  display: "0.333333333333333",
};

const oneOverTenToTheEleventh: ResultResponse = {
  result: `1.${"0".repeat(33)}E-11`,
  display: "1e-11",
};

const shown = (keys: string) => {
  const { value, pending } = displayOf(run(keys));
  return [value, pending];
};

describe("calculator state", () => {
  it.each([
    ["2 + 3 =", ["5", "2 + 3 ="]],
    ["2 + 3 *", ["5", "5 ×"]],
    ["2 + *", ["2", "2 ×"]],
    ["9 r", ["3", ""]],
    ["80 * 15 % =", ["12", "80 × 0.15 ="]],
    ["2 + 9 r =", ["5", "2 + 3 ="]],
    ["2 + 3 = 7", ["7", ""]],
    ["2 + 3 = * 4 =", ["20", "5 × 4 ="]],
    ["123 Backspace", ["12", ""]],
    ["1 Backspace Backspace", ["0", ""]],
    ["2 + 3 = Backspace", ["5", "2 + 3 ="]],
    ["5 + 3 Escape", ["0", ""]],
  ])("%s shows %j", (keys, expected) => {
    expect(shown(keys)).toEqual(expected);
  });

  it.each([
    ["1.2.3", "1.23"],
    [". 5", "0.5"],
    ["007", "7"],
    ["1234567890123456", "123456789012345"],
    ["0.12345678901234567", "0.1234567890"],
    ["1.123456789012", "1.1234567890"],
    ["12345678901234.56", "12345678901234.5"],
  ])("typing %s gives %s", (keys, text) => {
    expect(run(keys).text).toBe(text);
  });

  it("shows typed operands as typed, not formatted", () => {
    expect(shown("1234.5000 +")).toEqual(["1234.5000", "1234.5000 +"]);
  });

  it("replaces the display and drops the pending operator on a 400 error", () => {
    const failed = run("1 / 0 =");

    expect(displayOf(failed)).toEqual({
      pending: "",
      value: "Can’t divide by zero",
      isError: true,
    });
  });

  it.each(["+", "=", "r", ".", "Backspace"])(
    "keeps a 400 error when %s is pressed",
    (keys) => {
      const failed = run("1 / 0 =");

      expect(run(keys, failed).error).not.toBeNull();
    },
  );

  it("starts a new number when a digit follows a 400 error", () => {
    const failed = run("1 / 0 =");

    expect(displayOf(run("5", failed))).toMatchObject({
      value: "5",
      isError: false,
    });
  });

  it("clears a 400 error with C", () => {
    const failed = run("1 / 0 =");

    expect(run("Escape", failed).error).toBeNull();
  });

  it.each([
    ["0.10", "0.10", "0.10"],
    ["5.", "5.", "5"],
    [".", "0.", "0"],
    ["1.5 Backspace", "1.", "1"],
    ["1 Backspace", "0", "0"],
  ])("typing %s keeps text %s and value %s", (keys, text, value) => {
    expect(run(keys)).toMatchObject({ text, value });
  });

  it("keeps the typed dot on the pending line and sends the operand without it", () => {
    const state = run("5. + 3");

    expect(displayOf(run("5. +")).pending).toBe("5. +");
    expect(requestFor(state, "equals")?.operationCall).toEqual({
      operation: "add",
      firstOperand: "5",
      secondOperand: "3",
    });
  });

  describe("chaining a full-precision result", () => {
    it("sends the full result after an operator", () => {
      const chained = answerWith(run("1 / 3"), "multiply", oneThird);

      expect(requestFor(run("3", chained), "equals")?.operationCall).toEqual({
        operation: "multiply",
        firstOperand: oneThird.result,
        secondOperand: "3",
      });
    });

    it("sends the full result when an operator follows equals", () => {
      const finished = answerWith(run("1 / 3"), "equals", oneThird);

      expect(
        requestFor(run("1", run("+", finished)), "equals")?.operationCall,
      ).toEqual({
        operation: "add",
        firstOperand: oneThird.result,
        secondOperand: "1",
      });
    });

    it("sends the full result to sqrt", () => {
      const finished = answerWith(run("1 / 3"), "equals", oneThird);

      expect(requestFor(finished, "sqrt")?.operationCall).toEqual({
        operation: "sqrt",
        firstOperand: oneThird.result,
      });
    });

    it("shows the rounded display text", () => {
      const finished = answerWith(run("1 / 3"), "equals", oneThird);

      expect(displayOf(finished).value).toBe("0.333333333333333");
    });
  });

  describe("scientific notation results", () => {
    it("shows the value with a true minus sign", () => {
      const finished = answerWith(
        run("1 / 3"),
        "equals",
        oneOverTenToTheEleventh,
      );

      expect(displayOf(finished).value).toBe("1e−11");
    });

    it("shows the value on the pending line when chaining", () => {
      const chained = answerWith(
        run("1 / 3"),
        "multiply",
        oneOverTenToTheEleventh,
      );

      expect(displayOf(chained).pending).toBe("1e−11 ×");
    });

    it("shows the value in the finished equation", () => {
      const chained = answerWith(
        run("1 / 3"),
        "multiply",
        oneOverTenToTheEleventh,
      );

      const finished = answerWith(run("2", chained), "equals", {
        result: "2E-11",
        display: "2e-11",
      });

      expect(displayOf(finished).pending).toBe("1e−11 × 2 =");
    });

    it("ignores Backspace", () => {
      const finished = answerWith(
        run("1 / 3"),
        "equals",
        oneOverTenToTheEleventh,
      );

      expect(run("Backspace", finished)).toEqual(finished);
    });

    it("starts a new number when a digit follows", () => {
      const finished = answerWith(
        run("1 / 3"),
        "equals",
        oneOverTenToTheEleventh,
      );

      expect(run("7", finished)).toMatchObject({ text: "7", value: "7" });
    });
  });
});
