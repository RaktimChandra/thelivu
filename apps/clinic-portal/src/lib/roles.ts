// Who sees what in the portal. The server decides access (its routes and the
// database's row rules); this only keeps the screen to what each role may use, so
// nobody meets a button that would be refused.
import type { Role } from "../api/types";

export const ROLE_LABEL: Record<Role, string> = {
  platform_admin: "Owner",
  platform_support: "Owner · support (view only)",
  platform_billing: "Owner · billing",
  clinic_admin: "Clinic admin",
  clinician: "Clinician",
  clinic_viewer: "Viewer (view only)",
  clinic_billing: "Clinic billing",
};

/** What each role may open (reading) and change (writing). */
export function can(role: Role) {
  const ownerSide = role === "platform_admin" || role === "platform_support";
  return {
    /** The owner's side with clinical access: owner and support. */
    ownerSide,
    owner: role === "platform_admin",
    readOnly: role === "platform_support" || role === "clinic_viewer",
    patients: ownerSide || role === "clinic_admin" || role === "clinician" || role === "clinic_viewer",
    alerts: role === "clinic_admin" || role === "clinician" || role === "clinic_viewer",
    overview: ownerSide || role === "clinic_admin" || role === "clinic_viewer",
    staff: ownerSide || role === "clinic_admin" || role === "clinic_viewer",
    audit: ownerSide || role === "clinic_admin" || role === "clinic_viewer",
    dataQuality: ownerSide || role === "clinic_admin" || role === "clinic_viewer",
    billing: role === "platform_admin" || role === "platform_billing" || role === "clinic_admin" || role === "clinic_billing",
    billingWrite: role === "platform_admin" || role === "platform_billing",
    /** Clinics, email delivery, app errors: the service's own state. */
    service: ownerSide,
    /** Clinic staff accept the owner's agreements before working. */
    clinicStaff: role === "clinic_admin" || role === "clinician" || role === "clinic_viewer" || role === "clinic_billing",
  };
}

/** Where each role starts after signing in. */
export function home(role: Role): string {
  const c = can(role);
  if (c.ownerSide) return "/overview";
  if (!c.patients && c.billing) return "/billing";
  return "/patients";
}

/** Roles a person may give when adding staff: clinic admins add the four clinic
 * roles; the owner also adds support and billing staff of their own. */
export function rolesToGive(role: Role): Role[] {
  const clinic: Role[] = ["clinician", "clinic_admin", "clinic_viewer", "clinic_billing"];
  return role === "platform_admin" ? [...clinic, "platform_support", "platform_billing"] : clinic;
}
