import { describe, expect, it, vi } from "vitest";
import { render, screen } from "@testing-library/react";
import ErrorBoundary from "./ErrorBoundary";
import { _pendingErrorReports, _resetErrorReports } from "../lib/errorReport";

function Broken(): JSX.Element { throw new Error("page broke"); }

describe("ErrorBoundary", () => {
  it("shows a calm message instead of a blank screen and reports the error", () => {
    _resetErrorReports();
    vi.spyOn(console, "error").mockImplementation(() => undefined);   // React logs the caught error
    render(<ErrorBoundary><Broken /></ErrorBoundary>);
    expect(screen.getByRole("alert").textContent).toMatch(/Something went wrong on this page/);
    expect(screen.getByRole("button", { name: "Reload" })).toBeTruthy();
    expect(_pendingErrorReports().some((e) => e.message === "Error: page broke")).toBe(true);
    _resetErrorReports();
  });
});
