import { render, screen } from "@testing-library/react";
import { describe, expect, it } from "vitest";
import { ErrorMessage } from "./ErrorMessage";

describe("ErrorMessage", () => {
  it("renders nothing when message is null", () => {
    const { container } = render(<ErrorMessage message={null} />);

    expect(container).toBeEmptyDOMElement();
  });

  it("renders nothing when message is an empty string", () => {
    const { container } = render(<ErrorMessage message="" />);

    expect(container).toBeEmptyDOMElement();
  });

  it("renders the message when present", () => {
    render(<ErrorMessage message="division by zero" />);

    expect(screen.getByRole("alert")).toHaveTextContent("division by zero");
  });
});
