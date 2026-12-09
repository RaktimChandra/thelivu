import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ConsentPanel } from "./ConsentPanel";
import { demoSession } from "../api/client";

afterEach(cleanup);

describe("ConsentPanel", () => {
  it("shows each purpose and records a withdrawal after confirmation", async () => {
    vi.spyOn(window, "confirm").mockReturnValue(true);
    render(<ConsentPanel session={demoSession()} patientId="demo-0002" />);
    expect(await screen.findByText("Model training")).toBeTruthy();
    await waitFor(() => expect(screen.getAllByText("granted").length).toBe(2)); // care + research
    fireEvent.click(screen.getAllByText("Record withdrawal")[0]);
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Withdrawal recorded"));
    expect(screen.getAllByText("granted").length).toBe(1);
  });
});
