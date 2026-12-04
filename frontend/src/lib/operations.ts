import type { BinaryOperation } from "../models/operation";

export const OPERATION_SYMBOLS: Record<BinaryOperation, string> = {
  add: "+",
  subtract: "−",
  multiply: "×",
  divide: "÷",
  power: "^",
};

export const isBinaryOperation = (id: string): id is BinaryOperation =>
  Object.hasOwn(OPERATION_SYMBOLS, id);

export const formatDisplay = (display: string): string =>
  display
    .replace(/^-?\d+/, (integerPart) =>
      integerPart.replace(/\B(?=(\d{3})+$)/g, ","),
    )
    .replaceAll("-", "−");
