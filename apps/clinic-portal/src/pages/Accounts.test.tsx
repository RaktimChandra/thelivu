import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import { demoSession } from "../api/client";
import { EnrolPatient } from "../components/EnrolPatient";
import Staff from "./Staff";
import Alerts from "./Alerts";

afterEach(() => { cleanup(); vi.restoreAllMocks(); });
const type = (label: RegExp, value: string) => fireEvent.change(screen.getByLabelText(label), { target: { value } });

describe("Enrol patient", () => {
  it("rejects a trivial PIN, then shows the hand-over card with the new ID and PIN", async () => {
    render(<EnrolPatient session={demoSession()} onDone={() => undefined} />);
    type(/Name the patient uses/, "Lakshmi");
    type(/Date of birth/, "1988-03-21");
    type(/PIN/, "1234");
    fireEvent.click(screen.getByText("Enrol"));
    expect((await screen.findByRole("alert")).textContent).toContain("simple run");
    type(/PIN/, "4729");
    fireEvent.click(screen.getByText("Enrol"));
    expect(await screen.findByText("Hand-over card")).toBeTruthy();
    expect(screen.getByText(/^LAK-2103-/)).toBeTruthy();
    expect(screen.getByText("4729")).toBeTruthy();
  });
});

describe("Staff", () => {
  it("adds a clinician and disables them, never offering to disable yourself", async () => {
        render(<Staff session={demoSession()} />);
    expect(await screen.findByText("Dr. Demo")).toBeTruthy();
    expect(screen.getAllByText("Disable").length).toBe(2); // two colleagues, not yourself
    type(/^Name/, "Kavya S.");
    type(/Work email/, "kavya@clinic.example");
    type(/First password/, "short");
    fireEvent.click(screen.getByText("Add"));
    expect((await screen.findByRole("status")).textContent).toContain("12 characters");
    type(/First password/, "a long first password");
    fireEvent.click(screen.getByText("Add"));
    expect(await screen.findByText("Kavya S.")).toBeTruthy();
    fireEvent.click(screen.getAllByText("Disable")[2]);
    fireEvent.click(document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement);
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Kavya S. is disabled"));
  });
});

describe("Alerts", () => {
  it("records a follow-up note and clears the alert", async () => {
    render(<MemoryRouter><Alerts session={demoSession()} /></MemoryRouter>);
    fireEvent.click(await screen.findByText("Record follow-up"));
    type(/What was done/, "Called; resting today");
    fireEvent.click(screen.getByText("Save"));
    expect(await screen.findByText("No open alerts.")).toBeTruthy();
  });
});
