import type { BinaryOperation } from "./operation";

export interface PendingOperation {
  operation: BinaryOperation;
  value: string;
  text: string;
}

export interface CalculatorState {
  text: string;
  value: string;
  startsNewNumber: boolean;
  pending: PendingOperation | null;
  hasSecondOperand: boolean;
  error: string | null;
  finishedEquation: string | null;
}
