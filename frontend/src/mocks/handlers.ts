import { http, HttpResponse } from "msw";
import type { ErrorResponse, ResultResponse } from "../models/apiResponses";
import type { Operation } from "../models/operation";
import type { OperationCall } from "../models/operationCall";

export const OPERATION_URL = "/api/:operation";

export const DIVIDE_BY_ZERO = "Can’t divide by zero";

const OPERATIONS: Record<
  Operation,
  (firstOperand: number, secondOperand: number) => number
> = {
  add: (firstOperand, secondOperand) => firstOperand + secondOperand,
  subtract: (firstOperand, secondOperand) => firstOperand - secondOperand,
  multiply: (firstOperand, secondOperand) => firstOperand * secondOperand,
  divide: (firstOperand, secondOperand) => firstOperand / secondOperand,
  power: (firstOperand, secondOperand) => firstOperand ** secondOperand,
  sqrt: Math.sqrt,
  percent: (firstOperand) => firstOperand / 100,
};

export function evaluate(
  operationCall: OperationCall,
): ResultResponse | ErrorResponse {
  const firstOperand = Number(operationCall.firstOperand);
  const secondOperand =
    "secondOperand" in operationCall ? Number(operationCall.secondOperand) : 0;
  if (operationCall.operation === "divide" && secondOperand === 0) {
    return { error: DIVIDE_BY_ZERO };
  }
  const answer = OPERATIONS[operationCall.operation](
    firstOperand,
    secondOperand,
  );
  return { result: String(answer), display: String(answer) };
}

export const handlers = [
  http.post(OPERATION_URL, async ({ request, params }) => {
    const operands = (await request.json()) as object;
    const answer = evaluate({
      ...operands,
      operation: params.operation,
    } as OperationCall);
    return HttpResponse.json(answer, { status: "error" in answer ? 400 : 200 });
  }),
];
