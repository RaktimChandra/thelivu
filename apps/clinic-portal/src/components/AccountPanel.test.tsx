import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { AccountPanel } from "./AccountPanel";
import { api, demoSession } from "../api/client";

afterEach(cleanup);
const confirm = async () => fireEvent.click(await waitFor(() => document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement));

describe("AccountPanel", () => {
  it("pauses, refuses a short PIN, resets the PIN, signs out devices and downloads data", async () => {
    const s = demoSession();
    const p = (await api.patients(s))[5];
    let changed = 0;
    render(<AccountPanel session={s} patient={p} onChanged={() => changed++} />);
    fireEvent.click(screen.getByText("Pause"));
    await confirm();
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Paused"));
    fireEvent.change(screen.getByLabelText("New PIN"), { target: { value: "12" } });
    fireEvent.click(screen.getByText("Reset PIN"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("4 to 6 digits"));
    fireEvent.change(screen.getByLabelText("New PIN"), { target: { value: "58241" } });
    fireEvent.click(screen.getByText("Reset PIN"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("New PIN set: 58241"));
    fireEvent.click(screen.getByText("Sign out all devices"));
    await confirm();
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("All devices signed out"));
    const url = vi.fn(() => "blob:x");
    Object.assign(URL, { createObjectURL: url, revokeObjectURL: vi.fn() });
    fireEvent.click(screen.getByText("Download all data"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Download started"));
    expect(url).toHaveBeenCalled();
    expect(changed).toBeGreaterThanOrEqual(3);
    expect((await api.patients(s))[5].status).toBe("paused");
  });

  it("shows no account controls to the owner and none for an erased patient", async () => {
    const owner = demoSession("platform_admin");
    const p = (await api.patients(owner))[0];
    render(<AccountPanel session={owner} patient={p} onChanged={() => {}} />);
    expect(screen.queryByText("Pause")).toBeNull();
    cleanup();
    render(<AccountPanel session={demoSession()} patient={{ ...p, status: "erased" }} onChanged={() => {}} />);
    expect(screen.getByText(/identifying data was erased/)).toBeTruthy();
    expect(screen.queryByText("Reactivate")).toBeNull();
  });
});
