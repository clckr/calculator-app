import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { CalculatorView } from "./CalculatorView";

function renderView(
  overrides: Partial<React.ComponentProps<typeof CalculatorView>> = {},
) {
  const props = {
    operation: "add" as const,
    aInput: "",
    bInput: "",
    result: null,
    error: null,
    isLoading: false,
    isUnary: false,
    onOperationChange: vi.fn(),
    onAChange: vi.fn(),
    onBChange: vi.fn(),
    onSubmit: vi.fn(),
    ...overrides,
  };
  render(<CalculatorView {...props} />);
  return props;
}

describe("CalculatorView", () => {
  it("renders both operand fields for a binary operation", () => {
    renderView({ isUnary: false });

    expect(screen.getByLabelText(/first value/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/second value/i)).toBeInTheDocument();
  });

  it("hides the second operand field for a unary operation", () => {
    renderView({ isUnary: true });

    expect(screen.getByLabelText(/^value:/i)).toBeInTheDocument();
    expect(screen.queryByLabelText(/second value/i)).not.toBeInTheDocument();
  });

  it("calls onSubmit when the form is submitted", async () => {
    const user = userEvent.setup();
    const props = renderView();

    await user.click(screen.getByRole("button", { name: /calculate/i }));

    expect(props.onSubmit).toHaveBeenCalledTimes(1);
  });

  it("displays the result when present", () => {
    renderView({ result: 42 });

    expect(screen.getByRole("status")).toHaveTextContent("42");
  });

  it("displays an error message when present", () => {
    renderView({ error: "division by zero" });

    expect(screen.getByRole("alert")).toHaveTextContent(/division by zero/i);
  });

  it("disables the submit button while loading", () => {
    renderView({ isLoading: true });

    expect(screen.getByRole("button", { name: /calculating/i })).toBeDisabled();
  });

  it("calls onAChange when typing in the first operand field", async () => {
    const user = userEvent.setup();
    const props = renderView();

    await user.type(screen.getByLabelText(/first value/i), "5");

    expect(props.onAChange).toHaveBeenCalled();
  });
});
