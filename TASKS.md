# POS implementation checklist

The checklist tracks the requested production POS scope. A checked item means the capability is implemented and verified, not merely scaffolded.

## Phase 1 — Foundation

- [x] Confirm Laravel for Go v0.1.1 APIs and runtime configuration.
- [x] Define core business, user, role, permission, outlet, inventory, sales, purchasing, and audit schema/models.
- [x] Login/logout, authenticated profile/password changes, and email password reset with single-use expiring links and generic responses.
- [x] Review active database-backed sessions and end sessions on other devices; password changes revoke other sessions (production mail delivery still needs deployment credentials/configuration).
- [x] Enforce role and outlet authorization on implemented backend routes.
- [x] Build the Indonesian application shell and permission-aware navigation for implemented modules.
- [x] Add setup/seed path for the first owner account without production default credentials.

## Phase 2 — Master data

- [x] Product CRUD, archive/reactivation, viewable price history, CSV import/export, and active-outlet stock editing through the inventory ledger.
- [x] Product image upload uses the Laravel S3-compatible disk configured for Cloudflare R2, content-based image validation, and a 5 MB limit; replacement removes the old object and R2 public URLs appear in product management and POS. Upload and replacement have a feature test.
- [x] Brand/unit management, product associations, reactivation, and printable Code 39 barcode/price labels in 58 mm and 80 mm layouts.
- [x] Category create, update, and archive flows.
- [x] Supplier CRUD and purchase history foundation.
- [x] Customer CRUD and POS association with active-customer validation.
- [x] Customer purchase totals, transaction count, and average spend use completed sale/refund records.
- [x] Inactive products, categories, suppliers, customers, users, outlets, promotions, and payment methods remain listed, editable, and reactivatable; feature tests cover products, categories, suppliers, customers, users, outlets, promotions, and payment methods.
- [x] Loyalty settings, checkout point earning/redemption, auditable balance ledger, customer point history, and proportional point reversals for returns/voids.
- [x] Customer segmentation is derived from completed transaction count (prospect, first purchase, returning customer).
- [x] Loyalty feature tests cover earning/redemption, insufficient balance, inactive program, redemption limits, proportional partial/full return reversals, void reversal, and segment transitions.
- [x] Outlet create/update/deactivation and user create/update with outlet-scoped roles.
- [x] Owner-authorized custom role and permission management; built-in roles stay locked, and role deletion is blocked while assigned.
- [x] Payment-method management and persistent business tax settings; inactive payment methods remain editable/reactivatable and cannot break historical sale records.

## Phase 3 — Inventory and purchasing

- [x] Per-outlet inventory ledger, manual stock adjustments, and atomic stock opname reconciliation with audit movements.
- [x] Atomic per-outlet stock transfer with paired ledger movements and weighted average cost.
- [x] Outlet-scoped inventory valuation report uses current weighted-average stock cost.
- [x] Expiry batch support with FEFO checkout, lot-preserving returns/transfers, receipt tracking, manual adjustments, stock opname, and expiry visibility; focused feature tests pass.
- [x] Purchase orders, partial/full goods receipts, supplier payments, and audited supplier returns with inventory ledger movements and credit balance.
- [x] Checkout/receipt concurrency controls and negative-stock prevention for supported workflows.

## Phase 4 — POS core

- [x] Cashier shifts and cash movements (open, in/out, close, discrepancy), with separately managed outlet registers, register selection per shift, active-shift protection, outlet isolation, and audited register changes.
- [x] Server-side product search by name/SKU/barcode, category filtering, pagination, and F2/F4/F8/F9 shortcuts.
- [x] POS fullscreen mode hides application navigation and keeps the exit control available while scrolling.
- [x] Product variant SKUs have independent barcode/stock and visible labels through catalog and checkout.
- [x] Tax, notes, customer association, split tender, permission-gated discounts, and persistent hold/resume transactions.
- [x] Atomic checkout, manual payment recording, split payments, stock deduction, and duplicate prevention.
- [x] Thermal receipt layout selector, browser print/save PDF, and reprint entry point.

## Phase 5 — Extended operations

- [x] Sales history and audited partial/full return, refund recording, restocking, and cash reconciliation.
- [x] Authorized full sale void/reversal with stock restoration, refund, cash reconciliation, and audit log.
- [x] Fixed/percentage voucher codes with outlet, period, minimum subtotal, and atomic usage limits; buy-X-get-Y discounts the cheapest eligible whole units, supports category/customer targeting, and stays exclusive with manual discounts. Loyalty redemption is enforced and audited at checkout.
- [x] Outlet-scoped operational expense requests with manager approval/rejection, audit trail, and approved cash expenses reconciled against the originating open cashier shift.

## Phase 6 — Analytics

- [x] Dashboard overview metrics and recent sales/stock indicators from database records.
- [x] Sales report shows date-filtered totals, refunds, gross profit, approved operating expenses, estimated recorded operating profit, top products, category sales, and payment-method mix with CSV/print actions.
- [x] Inventory valuation report uses outlet-level weighted average cost with paginated, searchable product rows.
- [x] Purchasing report shows period orders and receipts, supplier totals, current outstanding orders/payables, and CSV/print actions.
- [x] Outlet-scoped daily sales and refund trends with CSV export; feature test passes.
- [x] Inventory movement, slow/dead stock, and expiry analytics; outlet isolation and expiry batch feature test passes.
- [x] Dedicated outlet-scoped financial cash flow and daily recorded movement report with CSV/print actions; cash-expense feature test passes.

## Phase 7 — UI/UX refinement

- [x] Preserve the user-designated `DESIGN.md` system and run the available Impeccable checks. Context loaded and the source detector reported no regex findings, while warning that parsed-page rules did not run; the installed binary does not provide the documented `audit` command. Authenticated browser captures are tracked below.
- [x] Create/edit data entry forms open in a right-side sheet across master data, inventory, purchasing, profile, and cashier shift workflows.
- [x] Responsive/accessibility review: POS category filters expose their selected state and primary navigation/checkout controls meet 44px touch height. Login, POS, Products, and Cash Registers were visually reviewed in Chromium at 320×740, 390×844, 768×1024, 1366×900, and 1920×1080. Login has 44px touch areas for the remember label and reset link, measured visible text contrast is at least 4.74:1, and it had no overflow, unnamed inputs, or browser errors. A rendered audit of 23 authenticated routes at those five viewport widths found no document-width overflow, unnamed fields/controls, or browser errors. Products, inventory, payment methods, transactions, customers, purchase orders, suppliers, outlets, cash registers, expenses, shifts, and promotions now use mobile cards without nested card borders. Populated 320px cards for expenses, shifts, and promotions were inspected visually. The shared sheet focus trap was fixed after testing found Tab could leave open sheets; Tab/Shift+Tab now remain inside all 13 tested sheets, Escape closes them, and POS F2/F4 focus the catalog search/customer selector. The sheet close target is 44×44px and a synthesized Chromium touch swipe moved compact navigation; a 390px touch tap added a product to the POS cart. F8 held the populated cart, resume restored it, and F9 completed checkout to the receipt with no browser errors. Impeccable's `shot` launcher did not discover the cached Chromium binary, and its `audit` command remains unavailable.
- [x] Verify POS and management routes at mobile, tablet, laptop, and wide desktop sizes; Chromium measured all 23 authenticated routes at 320×740, 390×844, 768×1024, 1366×900, and 1920×1080. There were no document-width overflows, unnamed form controls, or browser errors. POS, Products, and Cash Registers were visually reviewed at all five sizes; populated mobile cards for expenses, shifts, and promotions were captured and inspected.

## Phase 8 — Production hardening

- [x] Feature tests for authentication, authorization, outlet isolation, and critical workflows: auth, password reset, role/permission boundaries, rejection of switching to an unassigned outlet and report isolation for the selected outlet, checkout without a shift/underpayment/insufficient stock/inactive product/duplicate prevention, split tender and cash reconciliation, shift opening/cash movements/closing discrepancy, over-return rejection, loyalty reversals, purchase receipt/payment/return including weighted-average cost, over-receipt and overpayment rollback, and POS hold/resume.
- [x] Financial/inventory edge cases, duplicate requests, and concurrency tests.
  - [x] Verify duplicate checkout idempotency and last-unit stock contention with simultaneous HTTP requests through independent PostgreSQL application pools; one sale changes inventory/cash exactly once, while the competing cashier receives an insufficient-stock response.
  - [x] Concurrent manual stock-out and checkout cannot oversell the same last unit; one request succeeds and matching inventory movement, sale, and cash totals are asserted. Actor locks now follow checkout's user-first order to avoid PostgreSQL deadlocks across stock, shift, purchase, return, expense, and product-update writes. The race passed five consecutive runs.
  - [x] Concurrent product-form stock editing and checkout cannot oversell the same last unit; the accepted stock ledger movement matches whether the edit or sale acquired the lock first. The race passed five consecutive runs.
  - [x] Financial failure-path coverage includes checkout without shift, underpayment, inactive product, mixed-item checkout rollback, over-return rejection, multi-item transfer and goods-receipt rollback after an earlier item was processed, cash-expense approval rollback for insufficient balance, duplicate expense approval rejection, and supplier overpayment rejection. Concurrency coverage includes duplicate checkout, last-unit checkout/stock-out, product stock editing, stock transfer, goods receipt, sale return/refund, supplier payment, and shift close/cash movement. The four new PostgreSQL races passed five consecutive runs; `go test ./... -count=1` and `go vet ./...` passed after the final test additions.
  - [x] Concurrent stock-transfer requests from two distinct authorized users through independent PostgreSQL application pools cannot move the same last unit twice; the accepted transfer, rejected request, balances, and paired ledger movements are asserted. The race passed five consecutive runs.
  - [x] Concurrent full-return requests from two distinct cashiers cannot refund or restock the same sale item twice; the accepted return, rejected request, refund count, stock balance, and movement ledger are asserted. The race passed five consecutive runs.
  - [x] Concurrent goods-receipt requests from two authorized users cannot receive the same purchase-order quantity twice; the accepted receipt, rejected request, received quantity, stock balance, and movement ledger are asserted. The race passed five consecutive runs.
  - [x] Concurrent supplier payments that individually fit but exceed the purchase-order balance together cannot overpay; accepted/rejected responses, paid total, payment status, and payment ledger are asserted. The race passed five consecutive runs.
- [x] Lint, formatting, static analysis, feature tests, TypeScript typecheck, and production frontend build pass.
- [x] Deployment, backup/restore, environment, and operational documentation.
- [x] Document integration status: electronic tenders are manually recorded (no gateway/webhooks); production password-reset mail needs deployment transport credentials and delivery verification.
