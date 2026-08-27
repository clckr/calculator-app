import { ALL_OPERATIONS, OPERATION_LABELS } from "../../constants/calculator";
import type { OperationSelectorProps } from "../../types/calculator";

/**
 * Operation selector component, renders a set of radio buttons for selecting an operation
 * @param operation - Current selected operation
 * @param onChange - Callback when operation changes
 * @returns Operation selector component
 */
export function OperationSelector({
  operation,
  onChange,
}: OperationSelectorProps) {
  return (
    <fieldset className="operation-selector">
      <legend>Operation</legend>
      {ALL_OPERATIONS.map((op) => (
        <label key={op} className="operation-selector__option">
          <input
            type="radio"
            name="operation"
            value={op}
            checked={operation === op}
            onChange={() => onChange(op)}
          />
          {OPERATION_LABELS[op]}
        </label>
      ))}
    </fieldset>
  );
}
