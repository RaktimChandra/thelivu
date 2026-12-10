# ADR-0014 · Billing never locks patients out

- Status: accepted · 2026-12-10
- Context: The owner sells subscriptions to clinics and needs invoices, payments and a way to hold clinics to their plan. Patients are in treatment; cutting them off for a clinic's unpaid invoice would harm people who have no part in the contract.
- Decision:
  - Each clinic has its own contract on its billing account (fee, cycle, GST rate, patient limit), because prices differ per clinic.
  - The only automatic limit is the **patient limit**, checked in the database when a patient is enrolled. Withdrawn and erased patients do not count. Existing patients keep training.
  - Non-payment shows as "overdue" on the owner's overview and billing pages. Suspending a clinic stays a deliberate step by the owner (Clinics page), taken after the notice periods in the clinic agreement.
  - Invoices follow Indian GST practice: gap-free numbers per financial year (at most 16 characters), CGST + SGST within the seller's state and IGST across states, a bill of supply when the seller has no GSTIN, buyer and seller details copied at issue, never edited or deleted (void with a reason instead). A database trigger enforces this against every role.
  - Payments are recorded by the owner. Online payment (a gateway such as Razorpay) is a later step that needs the owner's merchant account and KYC.
- Consequences: the owner's accountant must confirm the SAC code and GST treatment before the first invoice; e-invoicing (IRN) applies only above the turnover threshold and is not built (GAP-REGISTER.md).
