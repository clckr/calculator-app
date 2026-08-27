import { render, screen } from "@testing-library/react";
import userEvent from "@testing-library/user-event";
import { afterEach, describe, expect, it, vi } from "vitest";
import * as api from "../../api/calculator";
import { CalculatorContainer } from "./CalculatorContainer";

describe("Calculator (container)", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("submits input and displays the result returned by the API", async () => {
    vi.spyOn(api, "calculate").mockResolvedValue({ result: 8 });
    const user = userEvent.setup();
    render(<CalculatorContainer />);

    await user.type(screen.getByLabelText(/first value/i), "5");
    await user.type(screen.getByLabelText(/second value/i), "3");
    await user.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByRole("status")).toHaveTextContent("8");
  });

  it("displays the backend's error message on failure", async () => {
    vi.spyOn(api, "calculate").mockRejectedValue(
      new api.ApiError("division by zero", 400),
    );
    const user = userEvent.setup();
    render(<CalculatorContainer />);

    await user.click(screen.getByLabelText(/division/i));
    await user.type(screen.getByLabelText(/first value/i), "5");
    await user.type(screen.getByLabelText(/second value/i), "0");
    await user.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(
      /division by zero/i,
    );
  });

  it("shows a client-side validation error without calling the API", async () => {
    const spy = vi.spyOn(api, "calculate");
    const user = userEvent.setup();
    render(<CalculatorContainer />);

    await user.click(screen.getByRole("button", { name: /calculate/i }));

    expect(await screen.findByRole("alert")).toHaveTextContent(/first value/i);
    expect(spy).not.toHaveBeenCalled();
  });

  it("hides the second operand field when sqrt is selected", async () => {
    const user = userEvent.setup();
    render(<CalculatorContainer />);

    await user.click(screen.getByLabelText(/square root/i));

    expect(screen.queryByLabelText(/second value/i)).not.toBeInTheDocument();
  });
});
