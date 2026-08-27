import type { OperandInputsProps } from "../../types/calculator";

/**
 * Operand inputs component, renders a set of input fields for entering operands
 * @param aInput - First operand value
 * @param bInput - Second operand value (optional for unary operations)
 * @param isUnary - Whether the operation is unary
 * @param onChangeA - Callback when first operand changes
 * @param onChangeB - Callback when second operand changes
 * @returns Operand inputs component
 */
export function OperandInputs({
  aInput,
  bInput,
  isUnary,
  onChangeA,
  onChangeB,
}: OperandInputsProps) {
  return (
    <div className="operand-inputs">
      <label className="operand-inputs__field">
        {isUnary ? "Value:" : "First value"}
        <input
          type="text"
          inputMode="decimal"
          value={aInput}
          onChange={(e) => onChangeA(e.target.value)}
          placeholder="e.g. 10"
        />
      </label>

      {!isUnary && (
        <>
          <label className="operand-inputs__field">
            Second value
            <input
              type="text"
              inputMode="decimal"
              value={bInput}
              onChange={(e) => onChangeB(e.target.value)}
              placeholder="e.g. 5"
            />
          </label>
        </>
      )}
    </div>
  );
}
