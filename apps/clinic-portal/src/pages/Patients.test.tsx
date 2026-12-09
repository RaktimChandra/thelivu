// @vitest-environment jsdom
import { describe, expect, it } from "vitest";
import { render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import Patients from "./Patients";
import { demoSession } from "../api/client";

describe("Patients page", () => {
  it("lists synthetic patients with today's status", async () => {
    render(<MemoryRouter><Patients session={demoSession()} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("Meena")).toBeTruthy());
    expect(screen.getByText("Signed in today")).toBeTruthy();
    expect(screen.getAllByRole("row").length).toBe(13);
  });
});

describe("Owner roster", () => {
  it("shows every clinic's patients with a clinic column and filter", async () => {
    const { fireEvent, cleanup } = await import("@testing-library/react");
    cleanup();
    render(<MemoryRouter><Patients session={demoSession("platform_admin")} /></MemoryRouter>);
    await waitFor(() => expect(screen.getByText("Revathi")).toBeTruthy());
    expect(screen.getAllByRole("row").length).toBe(21);
    expect(screen.getByRole("columnheader", { name: "Clinic" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Clinic"), { target: { value: "demo-2" } });
    expect(screen.getAllByRole("row").length).toBe(9);
    expect(screen.queryByText("Meena")).toBeNull();
  });
});
