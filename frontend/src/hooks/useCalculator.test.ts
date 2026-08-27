import { act, renderHook, waitFor } from "@testing-library/react";
import { afterEach, describe, expect, it, vi } from "vitest";
import * as api from "../api/calculator";
import { useCalculator } from "./useCalculator";

describe("useCalculator", () => {
  afterEach(() => {
    vi.restoreAllMocks();
  });

  it("starts with sensible defaults", () => {
    const { result } = renderHook(() => useCalculator());

    expect(result.current.operation).toBe("add");
    expect(result.current.aInput).toBe("");
    expect(result.current.bInput).toBe("");
    expect(result.current.result).toBeNull();
    expect(result.current.error).toBeNull();
    expect(result.current.isUnary).toBe(false);
  });

  it("switching to a unary operation updates isUnary and clears prior result/error", async () => {
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.setOperation("sqrt");
    });

    expect(result.current.isUnary).toBe(true);
    expect(result.current.result).toBeNull();
    expect(result.current.error).toBeNull();
  });

  it("sets a validation error and skips the API call when input is invalid", async () => {
    const spy = vi.spyOn(api, "calculate");
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.setAInput("not a number");
      result.current.setBInput("3");
    });
    act(() => {
      result.current.calculate();
    });

    expect(result.current.error).toMatch(/first value/i);
    expect(spy).not.toHaveBeenCalled();
  });

  it("calls the API and stores the result on success", async () => {
    vi.spyOn(api, "calculate").mockResolvedValue({ result: 8 });
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.setAInput("5");
      result.current.setBInput("3");
    });
    act(() => {
      result.current.calculate();
    });

    await waitFor(() => expect(result.current.result).toBe(8));
    expect(result.current.error).toBeNull();
  });

  it("stores the error message when the API call fails", async () => {
    vi.spyOn(api, "calculate").mockRejectedValue(
      new api.ApiError("division by zero", 400),
    );
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.setOperation("divide");
      result.current.setAInput("5");
      result.current.setBInput("0");
    });
    act(() => {
      result.current.calculate();
    });

    await waitFor(() => expect(result.current.error).toBe("division by zero"));
    expect(result.current.result).toBeNull();
  });

  it("omits the second operand from the API call for unary operations", async () => {
    const spy = vi.spyOn(api, "calculate").mockResolvedValue({ result: 3 });
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.setOperation("sqrt");
      result.current.setAInput("9");
    });
    act(() => {
      result.current.calculate();
    });

    await waitFor(() => expect(result.current.result).toBe(3));
    expect(spy).toHaveBeenCalledWith(
      { operation: "sqrt", a: 9, b: undefined },
      expect.anything(),
    );
  });

  it("silently ignores an aborted (superseded) request instead of surfacing it as an error", async () => {
    vi.spyOn(api, "calculate").mockRejectedValue(
      new DOMException("The operation was aborted", "AbortError"),
    );
    const { result } = renderHook(() => useCalculator());

    act(() => {
      result.current.setAInput("5");
      result.current.setBInput("3");
    });
    act(() => {
      result.current.calculate();
    });

    await waitFor(() => expect(result.current.isLoading).toBe(false));
    expect(result.current.error).toBeNull();
    expect(result.current.result).toBeNull();
  });
});
