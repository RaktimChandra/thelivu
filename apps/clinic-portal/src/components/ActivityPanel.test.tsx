import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { ActivityPanel, describe as say, staffAction } from "./ActivityPanel";
import { AccountPanel } from "./AccountPanel";
import { api, demoSession } from "../api/client";

afterEach(cleanup);

describe("ActivityPanel", () => {
  it("lists the timeline and filters by group", async () => {
    render(<ActivityPanel session={demoSession()} patientId="00000000-0000-4000-8000-000000000001" />);
    await screen.findByText(/I'm not feeling well/);
    const before = document.querySelectorAll(".timeline li").length;
    fireEvent.click(screen.getByRole("button", { name: "Training" }));
    await waitFor(() => expect(document.querySelectorAll(".timeline li").length).toBeLessThan(before));
    expect(screen.getByText(/not feeling well/)).toBeTruthy();
  });

  it("describes each kind in plain words", () => {
    expect(say({ at: "", kind: "consent", module_id: null, detail: { purpose: "model_training", granted: false, method: "app" } }))
      .toBe("Consent for model training: withdrawn (patient's choice in the app)");
    expect(say({ at: "", kind: "session", module_id: null, detail: { minutes: 31.6, games: 4, complete: true } })).toBe("Training session: 32 min, 4 games (complete)");
    expect(staffAction("create")).toBe("enrolled the patient");
    expect(staffAction("status:withdrawn")).toBe("set the status to withdrawn");
    expect(staffAction("consent_withdrawn:model_training")).toBe("recorded withdrawal of consent for model training");
    expect(staffAction("erase:identifiers")).toBe("erased the patient's identifying details");
    expect(say({ at: "", kind: "staff_action", module_id: null, detail: { action: "reset_pin", by: "Dr. K" } })).toBe("Dr. K reset the PIN");
  });
});

describe("Erasure", () => {
  it("is offered only for withdrawn patients and needs the ID typed", async () => {
    const s = demoSession();
    const p = (await api.patients(s))[0];
    await api.patchPatient(s, p.id, { status: "withdrawn" });
    const withdrawn = (await api.patients(s)).find((x) => x.id === p.id)!;
    let changed = 0;
    render(<AccountPanel session={s} patient={withdrawn} onChanged={() => changed++} />);
    fireEvent.change(screen.getByLabelText("Reason for erasure"), { target: { value: "patient asked in writing" } });
    fireEvent.click(screen.getByText("Erase"));
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Type the Thelivu ID"));
    fireEvent.change(screen.getByLabelText("Type the Thelivu ID to confirm"), { target: { value: p.thelivu_id } });
    fireEvent.click(screen.getByText("Erase"));
    fireEvent.click(await waitFor(() => document.querySelector(".confirm-box .btn:not(.ghost)") as HTMLElement));
    await waitFor(() => expect(screen.getByRole("status").textContent).toContain("Erased"));
    expect(changed).toBe(1);
    expect((await api.patients(s)).find((x) => x.id === p.id)!.display_name).toBe("Erased participant");
  });
});
