import type { Operation } from "../types/calculator";

/**
 * Operations that only require a single operand
 */
export const UNARY_OPERATIONS: readonly Operation[] = ["sqrt"];

/**
 * Readable labels for the operation selector UI
 */
export const OPERATION_LABELS: Record<Operation, string> = {
  add: "Addition (a + b)",
  subtract: "Subtraction (a - b)",
  multiply: "Multiplication (a × b)",
  divide: "Division (a ÷ b)",
  power: "Exponentiation (aᵇ)",
  sqrt: "Square root (√a)",
  percentage: "Percentage (a is what % of b)",
};

/**
 * All available operations for the calculator, in the order they should appear in the selector
 */
export const ALL_OPERATIONS: readonly Operation[] = [
  "add",
  "subtract",
  "multiply",
  "divide",
  "power",
  "sqrt",
  "percentage",
];
