import { describe, expect, it } from "vitest";
import { formatDisplay, formatResult } from "./operations";

describe("formatResult", () => {
  it.each([
    ["groups thousands", 1234567.5, "1,234,567.5"],
    ["rounds to 10 decimals", 0.33333333333333, "0.3333333333"],
    ["uses a true minus sign", -999999999999999, "−999,999,999,999,999"],
    ["shows the smallest result above zero in full", 1e-10, "0.0000000001"],
    [
      "shows 15 significant digits with decimals",
      17636684.1428571,
      "17,636,684.1428571",
    ],
  ])("%s", (_name, value, expected) => {
    expect(formatResult(value)).toBe(expected);
  });
});

describe("formatDisplay", () => {
  it.each([
    ["groups thousands", "1234567.5", "1,234,567.5"],
    ["does not group the fraction", "0.1234567", "0.1234567"],
    ["uses a true minus sign", "-999999999999999", "−999,999,999,999,999"],
    ["does not group three negative digits", "-999", "−999"],
    ["keeps a positive exponent sign", "1e+16", "1e+16"],
    ["uses a true minus sign in the exponent", "-1.2e-8", "−1.2e−8"],
    ["does not group the exponent", "1e-9999", "1e−9999"],
    [
      "shows 15 significant digits with decimals",
      "17636684.1428571",
      "17,636,684.1428571",
    ],
    ["shows zero", "0", "0"],
  ])("%s", (_name, display, expected) => {
    expect(formatDisplay(display)).toBe(expected);
  });
});
