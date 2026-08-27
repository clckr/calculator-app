import { CalculatorView } from "./CalculatorView";
import { useCalculator } from "../../hooks/useCalculator";

/**
 * Container component for the calculator
 * Connects the view to the business logic
 * @returns Calculator view with bound state and handlers
 */
export function CalculatorContainer() {
  const {
    operation,
    aInput,
    bInput,
    result,
    error,
    isLoading,
    isUnary,
    setOperation,
    setAInput,
    setBInput,
    calculate,
  } = useCalculator();

  return (
    <CalculatorView
      operation={operation}
      aInput={aInput}
      bInput={bInput}
      result={result}
      error={error}
      isLoading={isLoading}
      isUnary={isUnary}
      onOperationChange={setOperation}
      onAChange={setAInput}
      onBChange={setBInput}
      onSubmit={calculate}
    />
  );
}
