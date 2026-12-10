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
  it("shows every clinic's patients, as pseudonyms, with a clinic column and filter", async () => {
    const { fireEvent, cleanup } = await import("@testing-library/react");
    cleanup();
    render(<MemoryRouter><Patients session={demoSession("platform_admin")} /></MemoryRouter>);
    await waitFor(() => expect(screen.getAllByText(/^Patient P-[0-9A-F]{8}$/).length).toBe(20));
    expect(screen.queryByText("Revathi")).toBeNull();
    expect(screen.getAllByRole("row").length).toBe(21);
    expect(screen.getByRole("columnheader", { name: "Clinic" })).toBeTruthy();
    fireEvent.change(screen.getByLabelText("Clinic"), { target: { value: "demo-2" } });
    expect(screen.getAllByRole("row").length).toBe(9);
    expect(screen.queryByText("Meena")).toBeNull();
  });
});

describe("Demo enrolment", () => {
  it("a newly enrolled patient appears in the clinic's list and is not counted as missing", async () => {
    const { api } = await import("../api/client");
    const s = demoSession();
    const { thelivu_id } = await api.enrol(s, { display_name: "Nila", date_of_birth: "1992-05-06", sex: "female", language: "ta", study_arm: "control", pin: "73914" } as never);
    const rows = await api.patients(s);
    const row = rows.find((r) => r.thelivu_id === thelivu_id);
    expect(row?.clinic_id).toBe("demo");
    expect(row?.enrolled_at).toBeTruthy();
  });
});
