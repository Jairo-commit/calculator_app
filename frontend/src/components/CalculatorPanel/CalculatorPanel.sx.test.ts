import { describe, expect, it } from "vitest";
import { theme } from "../../theme";
import { fittedValueSx } from "./CalculatorPanel.sx";

describe("fittedValueSx", () => {
  it("never makes the result larger than the display typography", () => {
    expect(fittedValueSx(1)(theme).fontSize).toBe(
      "min(48px, calc(100cqi / 1 / 0.6))",
    );
  });

  it("shrinks the longest result, −0.000000123456789012345, to fit one line", () => {
    const longestResult = "−0.000000123456789012345";

    expect(fittedValueSx(longestResult.length)(theme).fontSize).toBe(
      "min(48px, calc(100cqi / 24 / 0.6))",
    );
  });
});
