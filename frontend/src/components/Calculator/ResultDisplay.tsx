import type { ResultDisplayProps } from "../../types/calculator";

/**
 * Result display component, renders the result of a calculation
 * @param result - The result to display (null if no calculation has been performed)
 * @returns Result display component
 */
export function ResultDisplay({ result }: ResultDisplayProps) {
  if (result === null) {
    return null;
  }

  return (
    <div className="result-display" role="status">
      <span className="result-display__label">Result:</span>
      <span className="result-display__value">{result}</span>
    </div>
  );
}
