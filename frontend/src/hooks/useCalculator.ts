import { useCallback, useEffect, useRef, useState } from "react";
import type { Operation, UseCalculatorResult } from "../types/calculator";
import { isUnaryOperation, validateInputs } from "../utils/validation";
import { ApiError, calculate as calculateApi } from "../api/calculator";

/**
 * Custom hook for calculator logic
 * Owns all calculator state and behavior: current operation, raw input strings, in-flight/result/error state,
 * and the calculator() action that validates input and calls the API.
 * @returns Calculator state and actions
 */
export function useCalculator(): UseCalculatorResult {
  const [operation, setOperation] = useState<Operation>("add");
  const [aInput, setAInput] = useState<string>("");
  const [bInput, setBInput] = useState<string>("");
  const [result, setResult] = useState<number | null>(null);
  const [error, setError] = useState<string | null>(null);
  const [isLoading, setIsLoading] = useState<boolean>(false);

  // Tracks request so a stale response can't overwrite a newer one
  const abortControllerRef = useRef<AbortController | null>(null);

  // Cleanup abort controller on unmount
  useEffect(() => {
    return () => {
      abortControllerRef.current?.abort();
    };
  }, []);

  const isUnary = isUnaryOperation(operation);

  // Handle operation change with reset
  const handleSetOperation = useCallback((next: Operation) => {
    setOperation(next);
    setResult(null);
    setError(null);
  }, []);

  const calculate = useCallback(() => {
    const validationError = validateInputs(operation, aInput, bInput);
    if (validationError) {
      setError(validationError);
      return;
    }

    // Cancel any previous in-flight request before starting a new one
    abortControllerRef.current?.abort();
    const controller = new AbortController();
    abortControllerRef.current = controller;

    setIsLoading(true);
    setError(null);

    const a = Number(aInput);
    const b = isUnary ? undefined : Number(bInput);

    calculateApi({ operation, a, b }, controller.signal)
      .then((response) => {
        setResult(response.result);
      })
      .catch((error: unknown) => {
        if (error instanceof DOMException && error.name === "AbortError") {
          return;
        }

        const message =
          error instanceof ApiError || error instanceof Error
            ? error.message
            : "Something went wrong. Please try again.";
        setError(message);
        setResult(null);
      })
      .finally(() => {
        setIsLoading(false);
      });
  }, [operation, aInput, bInput, isUnary]);

  return {
    operation,
    aInput,
    bInput,
    result,
    error,
    isLoading,
    isUnary,
    setOperation: handleSetOperation,
    setAInput,
    setBInput,
    calculate,
  };
}
