import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ResultDisplay } from "./ResultDisplay";

describe("ResultDisplay", () => {
  it("renders nothing when result is null", () => {
    const { container } = render(<ResultDisplay result={null} />);

    expect(container).toBeEmptyDOMElement();
  });

  it("renders the result value when present", () => {
    render(<ResultDisplay result={42} />);

    expect(screen.getByRole("status")).toHaveTextContent("42");
  });

  it("renders zero as a valid result, not as empty", () => {
    render(<ResultDisplay result={0} />);

    expect(screen.getByRole("status")).toHaveTextContent("0");
  });

  it("renders negative results correctly", () => {
    render(<ResultDisplay result={-15} />);

    expect(screen.getByRole("status")).toHaveTextContent("-15");
  });
});
