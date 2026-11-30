# Console M2 UI (mock) Implementation Plan

> **For agentic workers:** `frontend-react` only (`web/**`). Design: `docs/02-需求与设计/前端控制台-M2页面设计.md`.

**Goal:** Dual-role console shell with mock login; M2 pages shaped with mock data (channels, models, keys, usage, billing).

**Architecture:** AuthContext + role-gated nav; pages thin / features thick; mocks under `src/mocks/`; no real control-plane API.

**Tech:** Existing Vite React TS; CSS modules; sessionStorage mock session.

---

### Task 1: Auth + shell

**Files:**
- Create: `web/src/features/auth/AuthContext.tsx`, `RequireAuth.tsx`, `auth.css` if needed
- Create: `web/src/features/auth/LoginPanel.tsx` (+ module css)
- Create: `web/src/pages/LoginPage.tsx`
- Modify: `web/src/components/layout/AppShell.tsx` (+ css), `web/src/app/App.tsx`
- Test: `web/src/features/auth/auth.test.tsx` (role gating / login)

- [x] Mock session (`operator` | `tenant`) in sessionStorage
- [x] Role-based nav; logout; protect routes
- [x] `npm test` / typecheck green for auth

### Task 2: Mocks + shared UI

**Files:**
- Create: `web/src/mocks/*.ts`
- Create/extend: `web/src/components/ui/{TextField,Badge,EmptyState,Modal}.tsx` (+ css)
- Update: `web/src/types/api.ts`

- [x] Seed mock channels, model aliases, keys, usage, billing
- [x] Minimal form/dialog primitives

### Task 3: Pages

**Files:**
- Enhance: overview / channels / api-keys / usage features
- Create: `features/models/*`, `features/billing/*`, pages + routes

- [x] Operator: channels toggle mock, models list
- [x] Tenant: keys create-once plaintext, billing list
- [x] Both: usage summary + table; overview role-aware copy

### Task 4: Docs + verify

**Files:**
- Modify: `docs/02-需求与设计/详细设计.md` §9
- Modify: `web/README.md` if needed

- [x] Align §9 with dual-role nav
- [x] `npm run typecheck && npm test && npm run build`

