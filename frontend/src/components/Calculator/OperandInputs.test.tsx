import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { describe, expect, it, vi } from "vitest";
import { OperandInputs } from "./OperandInputs";

describe("OperandInputs", () => {
  it("shows both fields for a binary operation", () => {
    render(
      <OperandInputs
        aInput=""
        bInput=""
        isUnary={false}
        onChangeA={vi.fn()}
        onChangeB={vi.fn()}
      />,
    );

    expect(screen.getByLabelText(/first value/i)).toBeInTheDocument();
    expect(screen.getByLabelText(/second value/i)).toBeInTheDocument();
  });

  it("shows only one field, labeled generically, for a unary operation", () => {
    render(
      <OperandInputs
        aInput=""
        bInput=""
        isUnary={true}
        onChangeA={vi.fn()}
        onChangeB={vi.fn()}
      />,
    );

    expect(screen.getByLabelText(/^value:/i)).toBeInTheDocument();
    expect(screen.queryByLabelText(/first value/i)).not.toBeInTheDocument();
    expect(screen.queryByLabelText(/second value/i)).not.toBeInTheDocument();
  });

  it("reflects the current aInput and bInput values", () => {
    render(
      <OperandInputs
        aInput="5"
        bInput="3"
        isUnary={false}
        onChangeA={vi.fn()}
        onChangeB={vi.fn()}
      />,
    );

    expect(screen.getByLabelText(/first value/i)).toHaveValue("5");
    expect(screen.getByLabelText(/second value/i)).toHaveValue("3");
  });

  it("calls onChangeA when the first field changes", async () => {
    const user = userEvent.setup();
    const onChangeA = vi.fn();
    render(
      <OperandInputs
        aInput=""
        bInput=""
        isUnary={false}
        onChangeA={onChangeA}
        onChangeB={vi.fn()}
      />,
    );

    await user.type(screen.getByLabelText(/first value/i), "7");

    expect(onChangeA).toHaveBeenCalled();
  });

  it("calls onChangeB when the second field changes", async () => {
    const user = userEvent.setup();
    const onChangeB = vi.fn();
    render(
      <OperandInputs
        aInput=""
        bInput=""
        isUnary={false}
        onChangeA={vi.fn()}
        onChangeB={onChangeB}
      />,
    );

    await user.type(screen.getByLabelText(/second value/i), "4");

    expect(onChangeB).toHaveBeenCalled();
  });
});
