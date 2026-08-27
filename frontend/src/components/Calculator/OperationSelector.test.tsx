import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { ALL_OPERATIONS, OPERATION_LABELS } from "../../constants/calculator";
import { OperationSelector } from "./OperationSelector";

describe("OperationSelector", () => {
  it("renders one radio button per operation", () => {
    render(<OperationSelector operation="add" onChange={vi.fn()} />);

    const radios = screen.getAllByRole("radio");
    expect(radios).toHaveLength(ALL_OPERATIONS.length);
  });

  it("renders each operation's label", () => {
    render(<OperationSelector operation="add" onChange={vi.fn()} />);

    for (const op of ALL_OPERATIONS) {
      expect(screen.getByLabelText(OPERATION_LABELS[op])).toBeInTheDocument();
    }
  });

  it("marks the current operation as checked", () => {
    render(<OperationSelector operation="divide" onChange={vi.fn()} />);

    expect(screen.getByLabelText(OPERATION_LABELS.divide)).toBeChecked();
    expect(screen.getByLabelText(OPERATION_LABELS.add)).not.toBeChecked();
  });

  it("calls onChange with the selected operation when a different option is picked", async () => {
    const user = userEvent.setup();
    const onChange = vi.fn();
    render(<OperationSelector operation="add" onChange={onChange} />);

    await user.click(screen.getByLabelText(OPERATION_LABELS.sqrt));

    expect(onChange).toHaveBeenCalledWith("sqrt");
  });
});
