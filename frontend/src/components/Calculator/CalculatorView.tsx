import { OperationSelector } from "./OperationSelector";
import { OperandInputs } from "./OperandInputs";
import type { CalculatorViewProps } from "../../types/calculator";
import { ErrorMessage } from "./ErrorMessage";
import { ResultDisplay } from "./ResultDisplay";

/**
 * Presentational calculator view component that renders the complete calculator form.
 * This component displays all calculator sub-components and triggers the submission callback
 * when the form is submitted.
 * It displays the current operation, operand inputs, submit button, error messages, and results.
 *
 * @param operation - Currently selected operation (add, subtract, multiply, etc.)
 * @param aInput - First operand value as string
 * @param bInput - Second operand value as string (hidden for unary operations)
 * @param result - Calculation result (null if no calculation performed)
 * @param error - Error message to display (null if no error)
 * @param isLoading - Whether a calculation is currently in progress
 * @param isUnary - Whether the current operation is unary (only requires one operand)
 * @param onOperationChange - Callback when operation selection changes
 * @param onAChange - Callback when first operand input changes
 * @param onBChange - Callback when second operand input changes
 * @param onSubmit - Callback when form is submitted (calculate button clicked)
 * @returns Calculator form component
 */
export function CalculatorView({
  operation,
  aInput,
  bInput,
  result,
  error,
  isLoading,
  isUnary,
  onOperationChange,
  onAChange,
  onBChange,
  onSubmit,
}: CalculatorViewProps) {
  return (
    <form
      className="calculator"
      onSubmit={(e) => {
        e.preventDefault();
        onSubmit();
      }}
    >
      <h1 className="calculator__title">Calculator</h1>
      <OperationSelector operation={operation} onChange={onOperationChange} />
      <OperandInputs
        aInput={aInput}
        bInput={bInput}
        isUnary={isUnary}
        onChangeA={onAChange}
        onChangeB={onBChange}
      />

      <button type="submit" className="calculator__submit" disabled={isLoading}>
        {isLoading ? "Calculating..." : "Calculate"}
      </button>

      <ErrorMessage message={error} />
      <ResultDisplay result={result} />
    </form>
  );
}
