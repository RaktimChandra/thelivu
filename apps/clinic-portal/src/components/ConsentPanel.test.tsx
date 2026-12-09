import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ConsentPanel } from "./ConsentPanel";
import { demoSession } from "../api/client";

afterEach(cleanup);

describe("ConsentPanel", () => {
  it("shows each purpose and records a withdrawal after confirmation", async () => {
        render(<ConsentPanel session={demoSession()} patientId="demo-0002" />);
    expect(await screen.findByText("Model training")).toBeTruthy();
    await waitFor(() => expect(screen.getAllByText("granted").length).toBe(2)); // care + research
    fireEvent.click(screen.getAllByText("Record withdrawal")[0]);
    const ok = await waitFor(() => document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    expect(ok.textContent).toBe("Record withdrawal");
    fireEvent.click(ok);
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Withdrawal recorded"));
    expect(screen.getAllByText("granted").length).toBe(1);
  });
});

describe("ConsentPanel representative", () => {
  it("asks for the representative's name, then records who signed", async () => {
    render(<ConsentPanel session={demoSession()} patientId="demo-0003" />);
    await screen.findByText("Model training");
    fireEvent.change(screen.getByLabelText("Signed by"), { target: { value: "representative" } });
    const record = () => fireEvent.click(screen.getAllByText("Record consent")[0]);
    await waitFor(() => expect(screen.getAllByText("Record consent").length).toBeGreaterThan(0));
    record();
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("representative's name"));
    fireEvent.change(screen.getByLabelText("Name and relationship"), { target: { value: "Lakshmi, mother" } });
    record();
    await waitFor(() => expect(screen.getByText("by Lakshmi, mother")).toBeTruthy());
  });
});
