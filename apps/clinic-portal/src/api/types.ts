// Mirrors contracts/openapi.yaml (components.schemas).
export type Role = "platform_admin" | "platform_support" | "platform_billing"
  | "clinic_admin" | "clinician" | "clinic_viewer" | "clinic_billing";

export interface Session {
  token: string;
  userId?: string;
  role: Role;
  name: string;
  clinicId: string;
  demo: boolean;
  /** Admin signed in without two-factor where the server requires it. */
  needsTwoFactor?: boolean;
  /** The address this person signed in with (shown on My account). */
  email?: string;
  /** The clinic's name, shown in the menu (none for the owner's team). */
  clinicName?: string;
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
  /** App version at the last sign-in (null: before app 0.3.4). */
  app_version?: string | null;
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
  /** 1: the clinic's admins were emailed because nobody followed it up; 2: the owner too. */
  escalation_level?: number;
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
  /** Required for a patient under 18 on the day of enrolment. */
  guardian_name?: string;
  guardian_relation?: string;
  guardian_consent?: boolean;
  /** Seen the "possible duplicate" warning and going ahead (GAP G-087). */
  confirm_duplicate?: boolean;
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
  /** May see and set study arms (the study coordinator). */
  unblinded?: boolean;
  created_at: string;
  /** Last successful sign-in; null if never. */
  last_sign_in_at?: string | null;
  /** Invited by email and has not chosen a password yet. */
  invite_pending?: boolean;
}

export interface StaffIn {
  clinic_id?: string;
  email: string;
  name: string;
  role: Exclude<Role, "platform_admin">;
  /** Empty when inviting by email. */
  password: string;
  /** Email the person a link to choose their own password. */
  invite?: boolean;
}

export interface AuditEntry {
  at: string;
  actor_id: string;
  actor_name: string | null;
  actor_role: string;
  action: string;
  entity: string;
  entity_id: string;
  /** Where the request came from (API 2.12+); null for scheduled jobs and older entries. */
  ip?: string | null;
  user_agent?: string | null;
  request_id?: string | null;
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

// ---------------------------------------------------------------- owner's dashboard
export interface ClinicTotals {
  clinic_id: string;
  name: string;
  city: string;
  status: "active" | "suspended" | "closed";
  plan: string;
  enrolled: number;
  active: number;
  played_7d: number;
  trials_30d: number;
  open_alerts: number;
  staff: number;
  last_activity: string | null;
  monthly_fee_paise: number;
  patient_limit: number | null;
  outstanding_paise: number;
  overdue_invoices: number;
}
export interface DayTotals { day: string; patients: number; trials: number }
export interface Overview { clinics: ClinicTotals[]; days: DayTotals[] }

// ---------------------------------------------------------------- billing
export interface BillingSettings {
  seller_name: string;
  seller_address: string;
  seller_gstin: string;
  seller_state_code: string;
  sac_code: string;
  invoice_prefix: string;
  payment_terms_days: number;
  payment_note: string;
}
export interface BillingAccountIn {
  legal_name: string;
  address: string;
  state_code: string;
  gstin: string;
  billing_email: string;
  monthly_fee_paise: number;
  cycle_months: 1 | 3 | 6 | 12;
  gst_bp: number;
  patient_limit: number | null;
  next_period_start: string | null;
  /** The hospital's purchase-order number, printed on every invoice from now on. */
  po_number: string;
}
export interface BillingAccount extends Omit<BillingAccountIn, "billing_email"> {
  clinic_id: string;
  clinic_name: string;
  clinic_status: string;
  billing_email: string | null;
  enrolled: number;
  outstanding_paise: number;
  overdue_invoices: number;
}
export interface Party { name: string; address: string; gstin: string; state_code: string }
export interface Invoice {
  id: string;
  clinic_id: string;
  clinic_name: string;
  number: string;
  title: string;
  period_start: string;
  period_end: string;
  subtotal_paise: number;
  cgst_paise: number;
  sgst_paise: number;
  igst_paise: number;
  total_paise: number;
  gst_bp: number;
  seller: Party;
  buyer: Party;
  sac_code: string;
  status: "issued" | "paid" | "void";
  issued_on: string;
  due_on: string;
  paid_on: string;
  payment_ref: string;
  void_reason: string;
  payment_note: string;
  po_number: string;
  /** Money received, tax deducted at source, credit notes, and what is left to pay. */
  received_paise: number;
  tds_paise: number;
  credited_paise: number;
  balance_paise: number;
  /** Only when one invoice is fetched. */
  payments?: Receipt[];
  credit_notes?: CreditNote[];
}
export interface Receipt { id: number; received_on: string; amount_paise: number; tds_paise: number; ref: string; note: string }
export type ReceiptIn = Omit<Receipt, "id">;
export interface CreditNote {
  id: string; number: string; issued_on: string; subtotal_paise: number; cgst_paise: number; sgst_paise: number; igst_paise: number;
  total_paise: number; reason: string;
}
export interface MonthRow {
  month: string; clinic_id: string; clinic_name: string; invoiced_paise: number; taxable_paise: number; gst_paise: number;
  credited_paise: number; received_paise: number; tds_paise: number;
}
export type PaymentIn =
  | { status: "paid"; paid_on: string; payment_ref: string }
  | { status: "issued" }
  | { status: "void"; void_reason: string };

/** What the signed-in person may see (blinding, owner pseudonyms). */
export interface Access { study_arm: boolean; patient_names: boolean }

export interface MailHealth {
  health: { queued: number; retrying: number; failed: number; suppressed: number; oldest_queued: string | null };
  problems: { id: number; to: string; kind: string; created_at: string; attempts: number; last_error: string; suppressed: string | null }[];
  suppressions: { email: string; reason: "bounce" | "complaint" | "manual"; detail: string; created_at: string }[];
}

/** One time the service owner opened a patient's record (GAP G-102). */
export interface OwnerAccess { at: string; owner: string; action: string; what: string; patient: string; clinic: string }

/** A clinic's own settings (GAP G-063). missed_days: null = the service's default, 0 = off. */
export interface ClinicSettings { clinic_id: string; missed_days: number | null; default_missed_days: number }

/** An error reported by a patient's phone or a staff browser (GAP G-006, G-083). No identity. */
export interface ClientError {
  source: "app" | "portal"; app_version: string; platform: string; place: string; message: string;
  count: number; first_at: string; last_at: string;
}

/** A clinic's performance-drop alert rule (GAP G-062; meaning in services/api/migrations/0020). */
export interface PerfRule {
  enabled: boolean; metric: "accuracy" | "level" | "either"; recent_days: number; baseline_days: number;
  min_trials: number; drop_pct: number; level_drop: number; min_modules: number;
}
export interface PerfRuleState { clinic_id: string; saved: boolean; rule: PerfRule; default: PerfRule }

/** The roster's headline figures over every matching patient (API 2.12+; GAP G-079). */
export interface RosterCounts { total: number; active: number; signed_in_today: number; not_seen_3: number; open_alerts: number }

/** Need-to-know access (GAP G-075): who looks after a patient. */
export interface CareTeam { assigned_only: boolean; clinicians: { id: string; name: string; assigned: boolean }[] }

/** One row of a bulk enrolment spreadsheet (GAP G-085). */
export interface BulkRow { display_name: string; date_of_birth: string; sex?: string; language?: string; study_arm?: string }
export interface BulkResult { row: number; id: string; thelivu_id: string; display_name: string; pin: string }
/** A patient who may be the one being enrolled again (GAP G-087). */
export interface SimilarPatient { thelivu_id: string; display_name: string; status: string; enrolled_at: string }

/** A burst of failed sign-ins from one address (GAP G-108). */
export interface SecurityEvent { kind: "patient_pin_failures" | "staff_password_failures"; ip: string; failures: number; accounts: number; first_at: string; last_at: string }

/** One month of the service (owner side; G-088). Revenue is zero for support staff,
 * patient counts zero for billing staff: the server's row rules decide. */
export interface MonthTrend {
  month: string;
  clinics: number;
  enrolled: number;
  patients: number;
  active: number;
  retained: number;
  last_month_active: number;
  withdrawn: number;
  invoiced_paise: number;
  collected_paise: number;
  collected_clinics: number;
}
