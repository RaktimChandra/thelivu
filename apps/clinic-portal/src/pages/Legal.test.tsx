import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { MemoryRouter } from "react-router";
import Legal from "./Legal";
import Agreements from "./Agreements";
import { demoSession } from "../api/client";
import { Markdown } from "../lib/markdown";

afterEach(cleanup);

describe("Notices and agreements", () => {
  it("lets the owner draft from a template, refuses to publish with placeholders, then publishes, and staff must accept", async () => {
    const owner = demoSession("platform_admin");
    render(<MemoryRouter><Legal session={owner} /></MemoryRouter>);
    const open = async (kind: string) => {
      const rows = await screen.findAllByText(/English · v2026-12/);
      fireEvent.click(rows.find((b) => b.closest("div")?.querySelector(".k")?.textContent === kind)!);
      await waitFor(() => expect(document.querySelector(".card h2")?.textContent).toMatch(kind === "Staff terms of use" ? /terms for staff/i : /data processing/i));
    };
    const publish = async () => {
      fireEvent.click(screen.getByText("Publish"));
      fireEvent.click(await waitFor(() => document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement));
      await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Published"));
    };
    // The DPA has blanks to fill: publishing is refused until they are filled.
    await open("Data processing agreement");
    await screen.findByText(/Still to fill in before publishing/);
    expect((screen.getByText("Publish") as HTMLButtonElement).disabled).toBe(true);
    fireEvent.click(screen.getByText("Edit"));
    const area = screen.getByLabelText("Text (Markdown)") as HTMLTextAreaElement;
    fireEvent.change(area, { target: { value: area.value.replace(/\{\{(?!VERSION|DATE)[A-Z_]+\}\}/g, "Sample") } });
    fireEvent.click(screen.getByText("Save draft"));
    await waitFor(() => expect(screen.queryByText(/Still to fill in/)).toBeNull());
    await publish();
    await open("Staff terms of use");
    await publish();
    cleanup();

    // A clinician accepts their own terms but must wait for the clinic admin's DPA.
    let done = false;
    render(<Agreements session={demoSession("clinician")} onDone={() => { done = true; }} onSignOut={() => {}} />);
    await screen.findByText("Waiting for your clinic admin");
    expect(screen.getAllByRole("checkbox").length).toBe(1);
    const accept = screen.getByText("Accept") as HTMLButtonElement;
    expect(accept.disabled).toBe(true);
    fireEvent.click(screen.getByRole("checkbox"));
    fireEvent.click(accept);
    await waitFor(() => expect(screen.queryAllByRole("checkbox").length).toBe(0));
    expect(done).toBe(false);
    cleanup();

    // The clinic admin accepts the DPA for the clinic; everyone can work.
    render(<Agreements session={demoSession("clinic_admin")} onDone={() => { done = true; }} onSignOut={() => {}} />);
    fireEvent.click(await screen.findByRole("checkbox"));
    fireEvent.click(screen.getByText("Accept"));
    await waitFor(() => expect(done).toBe(true));
  });

  it("renders document text without interpreting HTML", () => {
    render(<Markdown text={"# Title\n\nHello <img src=x onerror=alert(1)> **bold** {{PLAN}}\n\n- [ ] tick me"} />);
    expect(document.querySelector("img")).toBeNull();
    expect(screen.getByText("bold").tagName).toBe("B");
    expect(screen.getByText("{{PLAN}}").tagName).toBe("MARK");
    expect(screen.getByText(/tick me/)).toBeTruthy();
  });
});
