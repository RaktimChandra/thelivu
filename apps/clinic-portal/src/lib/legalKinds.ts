import type { LegalKind } from "../api/types";

export const KIND_NAMES: Record<LegalKind, { name: string; who: string }> = {
  patient_notice: { name: "Patient privacy notice", who: "Shown to each patient in the app, in their language, before training. Patients make their optional choices there." },
  clinic_agreement: { name: "Clinic subscription agreement", who: "Accepted once per clinic by a clinic admin before the clinic can use Thelivu." },
  data_processing_agreement: { name: "Data processing agreement", who: "Accepted once per clinic by a clinic admin. Sets out how you process the clinic's patient data for them." },
  staff_terms: { name: "Staff terms of use", who: "Accepted by every clinic staff member for themselves (confidentiality, acceptable use)." },
  study_consent: { name: "Study consent form", who: "Printed and signed on paper; the signed version is recorded on each patient's Consent panel. Needs ethics committee approval." },
};
