// Mirrors contracts/openapi.yaml (components.schemas).
export type Role = "platform_admin" | "clinic_admin" | "clinician";

export interface Session {
  token: string;
  userId?: string;
  role: Role;
  name: string;
  clinicId: string;
  demo: boolean;
  /** Admin signed in without two-factor where the server requires it. */
  needsTwoFactor?: boolean;
}

export interface PatientSummary {
  id: string;
  thelivu_id: string;
  display_name: string;
  language: "en" | "ta" | "hi";
  status: string;
  study_arm: string | null;
  last_active: string | null;
  days_active_7: number;
  trials_today: number;
  signed_in_today: boolean;
  open_alerts: number;
  clinic_id?: string;
  clinic_name?: string;
  enrolled_at?: string;
}

export interface ActivityItem {
  at: string;
  kind: "session" | "block" | "strategy_response" | "transfer_log" | "readiness" | "break_offer" | "hint" | "alert" | "consent" | "override" | "legal" | "staff_action";
  module_id: string | null;
  detail: Record<string, unknown>;
}

export interface Erased {
  mode: "identifiers" | "all";
  erased_at: string;
  trials_deleted: number;
  events_deleted: number;
  sessions_deleted: number;
  alerts_deleted: number;
  overrides_deleted: number;
}

export interface DayPoint {
  day: string;
  trials: number;
  sessions: number;
  accuracy: number | null;
  rt_median_ms: number | null;
  omissions: number;
  commissions: number;
  minutes: number;
  complete: boolean;
}

export interface ModulePoint {
  day: string;
  module_id: string;
  level_max: number;
  level_end: number;
  accuracy: number;
  rt_median_ms: number | null;
  trials: number;
}

export interface Progress {
  patient_id: string;
  days: DayPoint[];
  modules: ModulePoint[];
}

export interface Override {
  level?: number | null;
  locked: boolean;
  floor?: number | null;
  ceiling?: number | null;
  goal_scale?: number | null;
  reason: string;
}

export interface Alert {
  id: number;
  patient_id: string;
  display_name: string;
  kind: string;
  context: string;
  created_at: string;
}

export interface ModuleGame {
  module_id: string;
  blocks: number;
  level: number;
  next_level: number;
  last_decision: "up" | "down" | "stay" | "locked" | "";
  last_reason: string;
  last_accuracy: number;
  recent_accuracy: number[] | null;
  fatigue_blocks: number;
  last_at: string;
}

export interface ModuleStrategy {
  module_id: string;
  answers: Partial<Record<"helped" | "little" | "not_really" | "other", number>>;
  responses: number;
}

export interface ModuleTransfer {
  module_id: string;
  logs: number;
  ratings: Partial<Record<"easy" | "ok" | "hard", number>>;
  last_at: string;
}

export interface Readiness {
  text_scale?: number;
  captions?: boolean;
  reading_support?: boolean;
  motor_factor?: number;
  motor_median_ms?: number;
  heard_voice?: boolean;
  reads_comfortably?: boolean;
  familiar?: Record<string, string>;
}

/** The client's three outcomes, kept apart (C12): game, strategy, transfer. */
export interface Outcomes {
  patient_id: string;
  game: ModuleGame[];
  strategy: ModuleStrategy[];
  transfer: ModuleTransfer[];
  readiness: Readiness | null;
  readiness_at: string | null;
  hints: number;
  break_offers: number;
}

export type ConsentPurpose = "care" | "research" | "product_improvement" | "model_training";

export interface ConsentIn {
  purpose: ConsentPurpose;
  granted: boolean;
  version: string;
  given_by?: "participant" | "representative";
  representative?: string;
  witness?: string;
}

/** Append-only consent record; the newest row per purpose is in force. */
export interface Consent extends ConsentIn {
  recorded_by: string | null;
  recorded_at: string;
  method?: "portal" | "app";
}

export interface NewPatient {
  display_name: string;
  date_of_birth: string; // YYYY-MM-DD; only the year is stored
  sex: "female" | "male" | "other" | "undisclosed";
  language: "en" | "ta" | "hi";
  study_arm: "intervention" | "control" | "none";
  pin: string;
}

export interface PatientPatch {
  status?: "active" | "paused" | "withdrawn";
  language?: "en" | "ta" | "hi";
  pin?: string;
}

export interface Clinic {
  id: string;
  name: string;
  city: string;
  plan: "trial" | "standard" | "research";
  status: "active" | "suspended" | "closed";
  patients: number;
  staff: number;
  created_at: string;
}

export type ClinicIn = Pick<Clinic, "name" | "city" | "plan">;

export interface Staff {
  id: string;
  clinic_id: string | null;
  email: string;
  name: string;
  role: Role;
  disabled: boolean;
  two_factor: boolean;
  created_at: string;
}

export interface StaffIn {
  clinic_id?: string;
  email: string;
  name: string;
  role: "clinic_admin" | "clinician";
  password: string;
}

export interface AuditEntry {
  at: string;
  actor_id: string;
  actor_name: string | null;
  actor_role: string;
  action: string;
  entity: string;
  entity_id: string;
}

export type LegalKind = "patient_notice" | "clinic_agreement" | "data_processing_agreement" | "staff_terms" | "study_consent";

export interface LegalDocument {
  id: string;
  kind: LegalKind;
  language: "en" | "ta" | "hi";
  version: string;
  title: string;
  body?: string;
  status: "draft" | "published" | "retired";
  created_at: string;
  updated_at: string;
  published_at: string | null;
  party?: "staff" | "clinic";
  can_sign?: boolean;
}

export interface LegalTemplate { kind: LegalKind; language: "en" | "ta" | "hi"; title: string; body: string }

export interface LegalAcceptance {
  kind: LegalKind;
  version: string;
  language: string;
  party: "patient" | "staff" | "clinic";
  party_name: string | null;
  clinic_name: string | null;
  accepted_by_name: string | null;
  accepted_at: string;
  choices: Record<string, boolean>;
}

export { MODULES, MODULE_IDS } from "./modules.generated";
