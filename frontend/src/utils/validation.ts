import type { Operation } from "../types/calculator";
import { UNARY_OPERATIONS } from "../constants/calculator";

/**
 * Checks if an operation is a unary operation (only requires one operand)
 * @param operation The operation to check
 * @returns true if the operation is unary, false otherwise
 */
export function isUnaryOperation(operation: Operation): boolean {
  return UNARY_OPERATIONS.includes(operation);
}

/**
 * Validates if a string is a valid number input
 * Rejects empty strings and anything that isn't a finite number
 * @param value The string to validate
 * @returns true if the string is a valid number, false otherwise
 */
export function isValidNumberInput(value: string): boolean {
  if (value.trim() === "") {
    return false;
  }

  const parsed = Number(value);
  return Number.isFinite(parsed);
}

/**
 * Validates the full set of inputs for a calculation before it's sent to the API.
 * Returns an error message if validation fails, or null if all inputs are valid.
 * @param operation The operation to perform
 * @param aInput The first operand as a string
 * @param bInput The second operand as a string (optional for unary operations)
 * @returns An error message if validation fails, or null if all inputs are valid
 */
export function validateInputs(
  operation: Operation,
  aInput: string,
  bInput: string,
): string | null {
  if (!isValidNumberInput(aInput)) {
    return "Please enter a valid number for the first value.";
  }

  if (!isUnaryOperation(operation) && !isValidNumberInput(bInput)) {
    return "Please enter a valid number for the second value.";
  }

  return null;
}
