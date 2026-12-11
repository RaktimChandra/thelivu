import { afterEach, describe, expect, it } from "vitest";
import { cleanup, fireEvent, render, screen, waitFor } from "@testing-library/react";
import { BulkEnrol, toRows } from "./BulkEnrol";
import { EnrolPatient } from "./EnrolPatient";
import { isoDate, parseCsv } from "../lib/csv";
import { demoSession } from "../api/client";

describe("spreadsheet enrolment (G-085)", () => {
  afterEach(cleanup);

  it("reads CSV as Excel saves it, Indian dates included", () => {
    const csv = 'Name;Date of birth;Sex;Language\r\n"Rao, Kavya";17/05/1990;F;Tamil\r\nSanjay P;1979-12-20;m;english\r\n\r\n';
    const rows = toRows(parseCsv(csv));
    expect(rows).toEqual([
      { display_name: "Rao, Kavya", date_of_birth: "1990-05-17", sex: "female", language: "ta", study_arm: "" },
      { display_name: "Sanjay P", date_of_birth: "1979-12-20", sex: "male", language: "en", study_arm: "" },
    ]);
    expect(isoDate("31-12-1985")).toBe("1985-12-31");
    expect(isoDate("next week")).toBe("");
  });

  it("enrols the list and shows a PIN sheet once", async () => {
    render(<BulkEnrol session={demoSession("clinician")} onDone={() => undefined} />);
    const file = new File(["name,date_of_birth\nLatha S,1984-03-02\nVinod M,1977-08-15\n"], "list.csv", { type: "text/csv" });
    fireEvent.change(screen.getByLabelText("CSV file"), { target: { files: [file] } });
    await waitFor(() => expect(screen.getByText("Enrol 2 patients")).toBeTruthy());
    fireEvent.click(screen.getByText("Enrol 2 patients"));
    await waitFor(() => expect(screen.getByText(/PIN sheet: 2 patients enrolled/)).toBeTruthy());
    expect(screen.getAllByText(/^\d{5}$/).length).toBe(2);
  });
});

describe("duplicate warning (G-087)", () => {
  afterEach(cleanup);
  it("asks before enrolling a second Meena", async () => {
    render(<EnrolPatient session={demoSession("clinician")} onDone={() => undefined} />);
    fireEvent.change(screen.getByLabelText("Name the patient uses"), { target: { value: "Meena" } });
    fireEvent.change(screen.getByLabelText("Date of birth"), { target: { value: "1990-01-01" } });
    fireEvent.change(screen.getByLabelText(/PIN/), { target: { value: "48261" } });
    fireEvent.click(screen.getByText("Enrol"));
    await waitFor(() => expect(screen.getByRole("alert").textContent).toMatch(/already enrolled/));
    fireEvent.click(screen.getByText("It is a different person: enrol"));
    await waitFor(() => expect(screen.getByText("Hand-over card")).toBeTruthy());
  });
});
