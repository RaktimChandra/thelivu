import { afterEach, describe, expect, it, vi } from "vitest";
import { cleanup, render } from "@testing-library/react";
import { MovePatient } from "./MovePatient";
import { api, demoSession } from "../api/client";
import type { PatientSummary } from "../api/types";

afterEach(() => { cleanup(); vi.restoreAllMocks(); });

const patient = { id: "p1", clinic_id: "c1", display_name: "Meena", thelivu_id: "MEE-1204-7P" } as unknown as PatientSummary;

describe("move patient", () => {
  it("only the platform admin asks for the clinic list (a clinician's page makes no refused request)", async () => {
    const list = vi.spyOn(api, "clinics").mockResolvedValue([]);
    for (const role of ["clinician", "clinic_admin", "clinic_viewer", "platform_support"] as const) {
      render(<MovePatient session={{ ...demoSession(), role }} patient={patient} onMoved={() => undefined} />);
    }
    expect(list).not.toHaveBeenCalled();
    render(<MovePatient session={{ ...demoSession(), role: "platform_admin" }} patient={patient} onMoved={() => undefined} />);
    expect(list).toHaveBeenCalledTimes(1);
  });
});
