# Product

<!-- impeccable:product-schema 1 -->

## Platform

web

## Stack

Laravel for Go with the existing Inertia, React, TypeScript, and Tailwind CSS frontend; PostgreSQL for persistent business data. Preserve the installed framework and project structure. Do not reinitialize the repository or assume Laravel PHP APIs.

## Users

The primary users are owners and staff of minimarkets, retail stores, and modern grocery businesses. Owners oversee the business and its outlets; admins manage master data and operations; managers monitor outlets and approve exceptions; cashiers process sales and manage their own shifts; warehouse staff receive goods and manage inventory.

## Product Purpose

Provide a production-oriented point-of-sale system for running the retail operating cycle across one organization and one or more outlets: procurement, inventory, checkout, payments, cashier shifts, returns, and operational reporting. Success means staff can complete daily work efficiently while transactions, stock, and financial calculations remain accurate, persistent, and auditable. The repository currently contains a Laravel for Go starter, not these completed product capabilities.

## Positioning

The intended product brings purchasing, inventory movements, sales, cashier operations, and reporting into one auditable workflow across outlets. Its intended distinction is operational continuity and data integrity, including a stock movement ledger and backend-controlled financial calculations. Market differentiation has not been independently validated.

## Operating Context

The system is used during in-store retail operations, especially fast cashier checkout on desktop and tablet, with staff workflows for receiving stock, managing outlets, and reviewing reports. Product search should support keyboard-entered barcode scanners. Electronic payment records must be distinguished from verified payment-gateway integrations. The application interface uses Indonesian, IDR, Indonesian number formatting, and the Asia/Jakarta time zone. Code and technical documentation use English.

## Capabilities and Constraints

The requested product scope includes authentication and role-based, outlet-scoped authorization; dashboards; POS checkout and receipts; product, supplier, customer, and outlet management; inventory movements; purchasing and goods receipt; sales returns and refunds; promotions and loyalty; cashier shifts and cash movements; reports; and persistent settings.

Critical calculations and authorization belong on the backend. Checkout, receiving, returns, refunds, and stock transfers must preserve atomicity and audit history. Stock changes must use an inventory movement ledger, prevent negative stock by default, and handle concurrent updates. Financial values must not use floating-point arithmetic; sales must preserve historical price and cost snapshots. The business is one organization with optional multiple outlets, not a SaaS multi-tenant platform. These are requirements, not claims that the current starter already implements them.

## Brand Commitments

The user requires future UI work to follow the existing `DESIGN.md`. That file names “Ember Studio,” but the product name has not been confirmed; do not present Ember Studio as the POS product name without confirmation. Interface copy is Indonesian, and technical naming and documentation are English.

## Evidence on Hand

The repository contains the Laravel for Go starter, its Inertia/React welcome page, and an existing `DESIGN.md`. The current README and root route describe or render the framework starter rather than retail functionality. No confirmed retail operating data, customer proof, payment-gateway credentials, or POS brand assets were found in the inspected project files. Do not fabricate these.

## Product Principles

- Keep checkout fast and straightforward for frontline staff.
- Make inventory and financial changes traceable to their source actions.
- Treat the backend and database as the authority for permissions, prices, payments, and stock.
- Prefer accurate, consistent records over premature optimization.
- Report only what the underlying data supports; label estimates and unverified integrations honestly.

## Accessibility & Inclusion

Support desktop, laptop, tablet, and mobile layouts; optimize POS interactions for desktop and tablet while keeping other screens usable on mobile. Require visible keyboard focus, keyboard navigation, labeled forms, WCAG AA contrast, and essential status information that is not conveyed by color alone.
