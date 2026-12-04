import type { BinaryOperation, UnaryOperation } from "./operation";

export type OperationCall =
  | { operation: UnaryOperation; firstOperand: string }
  | {
      operation: BinaryOperation;
      firstOperand: string;
      secondOperand: string;
    };
