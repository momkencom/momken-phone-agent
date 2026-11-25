# Momken Phone Agent Console Implementation Plan

> **For agentic workers:** REQUIRED SUB-SKILL: Use superpowers:executing-plans to implement this plan task-by-task. Steps use checkbox (`- [x]`) syntax for tracking.

**Goal:** Deliver a responsive Arabic/English SaaS-style Next.js console for the existing Momken Phone Agent, with real backend/device status and safe server-side MCP tool execution.

**Architecture:** Add an isolated `console/` Next.js App Router application. Next.js server routes call the existing Go backend over loopback using server-only MCP/device tokens; Nginx preserves the existing Android/MCP paths and routes console traffic to Next.js. Since the HTTPS hostname is internet-reachable, protect console and console APIs with Nginx Basic Auth while leaving token-authenticated Android/MCP paths independent.

**Tech Stack:** Next.js 16.4.6, React 19.3.1, TypeScript, Tailwind CSS 4.3.5, shadcn/ui v4, Lucide React 1.79.0, Zod 4.6.7, Vitest 5.1.1, IBM Plex Sans Arabic.

**Spec:** `docs/superpowers/specs/2026-11-25-phone-agent-console-design.md`

## Global Constraints

- Console app lives in `console/`; do not mix it with Android or Go source trees.
- Go remains bound to `127.0.0.1:8765`; Next.js binds to `127.0.0.1:3000`.
- `/mcp`, `/agent/*`, and `/healthz` must continue to reach Go.
- Secrets are server-only and must never use `NEXT_PUBLIC_*`, client props, or browser storage.
- Protect `/`, `/api/console/*`, and static console routes with Nginx Basic Auth; do not apply Basic Auth to `/mcp`, `/agent/*`, or `/healthz` because those have their own backend authorization or health semantics.
- Do not implement Momken Identity, multi-tenancy, database persistence, billing, or public signup.
- Do not use `momken-build`; use direct npm, Go, systemd, and Nginx commands.
- Do not read or print `/etc/momken-phone-agent.env` or any token value.
- Do not alter existing Android build outputs or rebuild the Android app.
- Repository currently has no `.git`; do not initialize Git or make commits without user instruction.

## Review Focus

- Missing or malformed server tokens must return a safe unavailable response without exposing environment values.
- Unknown MCP tool names and malformed arguments must be rejected before dispatch.
- Offline Android agent / long-poll timeouts must show offline or timeout states, not false success.
- Sensitive tool calls must require explicit user confirmation in the UI and remain subject to Android-side approval.
- Nginx routing and auth must not intercept Android agent long-poll requests or MCP bearer-auth requests.

---

### Task 1: Make Android relay presence reflect active polling

**Files:**
- Modify: `server/internal/relay/relay.go`
- Test: `server/internal/relay/relay_test.go`

**Interfaces:**
- Produces: authenticated `GET /agent/status` reports a recent `lastSeen` when the Android agent is actively polling `/agent/next`, even when no task is queued.

- [x] **Step 1: Write failing test** `TestDevicePollUpdatesLastSeenBeforeWaitingForCommand`; seed `lastSeen` older than 45 seconds, issue an authenticated `/agent/next` request with an already-cancelled request context, then assert `/agent/status` reports `connected: true` and a recent timestamp.
- [x] **Step 2: Run RED** `cd server && go test ./internal/relay -run TestDevicePollUpdatesLastSeenBeforeWaitingForCommand -count=1`; expected failure: status reports disconnected because idle polls currently do not update `lastSeen`.
- [x] **Step 3: Implement** update `lastSeen = time.Now()` immediately after successful authentication in `next`, before waiting for a queued task. Keep the existing 20-second long poll.
- [x] **Step 4: Run GREEN** `cd server && go test ./internal/relay -count=1`; expected all relay tests pass.

### Task 2: Scaffold isolated Next.js console and design foundation

**Files:**
- Create: `console/package.json`, `console/tsconfig.json`, `console/next.config.ts`, `console/postcss.config.mjs`, `console/eslint.config.mjs`, `console/app/layout.tsx`, `console/app/globals.css`, `console/lib/utils.ts`, shadcn configuration and required UI primitives.
- Modify: root documentation with console development/run instructions.

**Interfaces:**
- Produces: standalone Next.js application runnable from `console/` with `npm run dev`, `npm run lint`, `npm run typecheck`, and `npm test`.

- [x] **Step 1: Scaffold** App Router + TypeScript + Tailwind v4 using the pinned latest stable versions above; configure shadcn/ui v4 conventions and IBM Plex Sans Arabic with appropriate Latin fallback.
- [x] **Step 2: Configure** path aliases, strict TypeScript, ESLint, Vitest, and minimal reusable UI primitives (button, card, badge, tabs, dialog, input, select, separator, skeleton, tooltip, dropdown menu).
- [x] **Step 3: Verify** install with `npm install`, then `npm run lint`, `npm run typecheck`, and `npm test`; expected all pass on the clean scaffold.

### Task 3: Build and test the secure server-side backend adapter

**Files:**
- Create: `console/lib/server/backend.ts`, `console/lib/tools.ts`, `console/lib/validation.ts`, `console/app/api/console/status/route.ts`, `console/app/api/console/tools/route.ts`, related Vitest tests.

**Interfaces:**
- `getConsoleStatus(): Promise<ConsoleStatus>` fetches Go `/healthz` and authenticated `/agent/status` server-side.
- `callPhoneTool(name: AllowedToolName, args: ToolArguments): Promise<ToolCallResult>` sends JSON-RPC `tools/call` to Go `/mcp` using `MOMKEN_MCP_TOKEN`.
- `GET /api/console/status` returns only backend/device status fields; never tokens or raw headers.
- `GET /api/console/tools` returns the allow-listed tool catalogue without credentials.
- `POST /api/console/tools` validates tool name and arguments with Zod before dispatch and returns a sanitized result/error.

- [x] **Step 1: Write failing tests** for every supported tool's argument schema, rejection of unknown tool names, rejection of invalid coordinates/URLs/text, and safe status serialization with absent secrets.
- [x] **Step 2: Run RED** `npm test`; expected tests fail because adapter/validation modules do not yet exist.
- [x] **Step 3: Implement** server-only backend client, strict allow-list validation for all nine MCP tools, bounded fetch timeouts, and sanitized API responses. Keep screenshot payloads bounded and do not log screen/notification/file contents.
- [x] **Step 4: Run GREEN** `npm test`, then `npm run typecheck`; expected all adapter tests and types pass.

### Task 4: Implement SaaS-modern responsive console UI

**Files:**
- Create: `console/app/(console)/layout.tsx`, `console/app/(console)/page.tsx`, `console/app/(console)/devices/page.tsx`, `console/app/(console)/tools/page.tsx`, `console/app/(console)/activity/page.tsx`, `console/app/(console)/settings/page.tsx`, focused components under `console/components/` and tests.

**Interfaces:**
- Dashboard consumes only `/api/console/*` endpoints; no browser code accesses Go tokens or Go backend directly.
- Shared locale/theme state supports Arabic/English, RTL/LTR, and light/dark/system themes.

- [x] **Step 1: Write failing tests** for locale direction switching, tool confirmation gating, offline/error/empty states, and mobile navigation behavior.
- [x] **Step 2: Run RED** `npm test`; expected UI behavior tests fail before components are implemented.
- [x] **Step 3: Implement** sidebar/topbar, overview KPIs, actual backend/device connection status, device details, searchable MCP tool catalogue with schema-driven forms, explicit confirmation for sensitive operations, session-only activity feed (clearly labeled non-persistent), and settings.
- [x] **Step 4: Run GREEN** `npm test`, `npm run lint`, and `npm run typecheck`; expected all pass.

### Task 5: Deploy console safely and preserve existing public routes

**Files:**
- Create: `deploy/momken-phone-console.service`, console deployment notes.
- Modify: `/etc/nginx/sites-available/dev.phone.momken.com` (with timestamped backup before editing).

**Interfaces:**
- Next.js service listens only on `127.0.0.1:3000` and loads secrets from the existing root-managed environment file without printing them.
- Nginx routes `/mcp`, `/agent/`, and `/healthz` to `127.0.0.1:8765`; console routes and `/api/console/*` to `127.0.0.1:3000` with Basic Auth.

- [x] **Step 1: Add service** with `User=barakanid`, loopback binding, restart policy, `EnvironmentFile=/etc/momken-phone-agent.env`, and server-only backend URL. Validate service unit before enabling.
- [x] **Step 2: Configure Nginx** with exact backend path locations before the protected frontend catch-all. Generate a unique Basic Auth credential and store only its hash in a root-protected htpasswd file; provide the plaintext once to the user. Keep `/mcp`, `/agent/`, `/healthz` outside Basic Auth.
- [x] **Step 3: Verify** `nginx -t`, service active, `http://127.0.0.1:3000`, public HTTPS console returns 401 without Basic Auth and 200 with it, `/healthz` remains 200, and unauthenticated `/mcp` and `/agent/status` remain 401 from Go.
- [x] **Step 4: Run full verification** `cd console && npm test && npm run lint && npm run typecheck && npm run build`; `cd server && go test ./...`; inspect service and Nginx logs without printing secrets.
