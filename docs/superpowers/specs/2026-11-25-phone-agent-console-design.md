# Momken Phone Agent Console — Design

## Intent
Build a modern, responsive SaaS-style web console for the existing Momken Phone Agent, initially operated by one administrator managing their own Android device. Keep the architecture ready for future organizations, members, roles, and multiple devices without implementing multi-tenancy now.

## Goals
- Provide an Arabic/English, RTL/LTR dashboard with a polished shadcn/ui v4 visual system.
- Show backend health and the Android agent's connection/last-seen state.
- Present the nine existing MCP tools and their permission requirements clearly.
- Allow an administrator to invoke supported MCP tools from the console with explicit confirmation for sensitive actions.
- Keep all MCP/device bearer tokens on the server; never expose them to browser JavaScript.
- Keep Android agent traffic working at `/agent/*` and MCP at `/mcp` on `https://dev.phone.momken.com`.
- Run Next.js on loopback port 3000 and Go on loopback port 8765; Nginx routes console traffic to Next.js and API/agent paths to Go.

## Non-goals
- No public signup, billing, tenant isolation, organization management, or member invitations in this first release.
- No replacement of the Android app or Go MCP service.
- No direct browser access to secret-bearing backend endpoints.
- No production deployment or public backend listener; retain the existing HTTPS reverse proxy and loopback-only services.

## Approaches
1. **Single-admin console with a Next.js server-side backend adapter (recommended).** Next.js owns the UI and server routes; server-only environment variables authorize requests to Go. Lowest complexity, keeps secrets off-device, and leaves a clean seam for future tenant-aware authorization.
2. Multi-tenant SaaS immediately. Requires identity, tenant-scoped persistence, roles, invitations, and isolation not present in the current project; expands scope and risk substantially.
3. Browser-only dashboard calling Go directly. Simpler initially, but exposes credential-handling concerns and requires broadening the existing backend's browser-facing authentication/CORS model; not recommended.

## Architecture and stack
- Next.js App Router, TypeScript, latest stable compatible release.
- Tailwind CSS and shadcn/ui v4 components; Lucide icons; Recharts only where useful.
- React Server Components by default; client components only for interactive controls.
- Next.js route handlers/server-only adapter for health, device status, and MCP calls.
- Existing Go backend remains authoritative for MCP and device relay.
- Next.js listens on `127.0.0.1:3000`; Go remains on `127.0.0.1:8765`.
- Nginx sends `/mcp`, `/agent/`, and `/healthz` to Go; all console routes and `/api/console/*` go to Next.js. Preserve WebSocket/streaming and long-poll headers/timeouts for agent traffic.

## Initial screens
- Overview: backend health, device online/last-seen, quick actions, recent console activity (in-memory initially; no durable audit store).
- Device: model/OS/app details from `get_device_info`, connection state, setup guidance.
- Tools: searchable list of the nine MCP tools, required Android permissions, argument forms, results, and explicit confirmation for sensitive actions.
- Settings: endpoint display, language/theme preferences; never display tokens.

## Security and constraints
- Store MCP and device tokens in root-protected server environment only; never serialize them into client props or `NEXT_PUBLIC_*` variables.
- Validate tool names and argument schemas server-side; use allow-listed existing MCP tools only.
- Require explicit confirmation before screenshot, notification, tap, type, or file-reading actions; respect Android-side approval gates.
- Do not add Momken Identity or an in-app login flow for this single-admin development console. Because the HTTPS hostname is internet-reachable, protect the console and its `/api/console/*` routes with Nginx Basic Auth. Keep `/mcp`, `/agent/*`, and `/healthz` outside that Basic Auth boundary because they retain their own backend authorization or health semantics. Add real application authentication before any multi-user rollout.
- Do not log authorization headers, tokens, notification contents, or captured screen contents.
- Existing relay `lastSeen` currently updates on task delivery/result rather than every idle poll; dashboard connection accuracy may require a small Go relay fix and tests.

## Acceptance criteria
- `https://dev.phone.momken.com/` serves the Next.js console while `/healthz`, `/mcp`, and `/agent/*` continue reaching Go.
- Dashboard displays real backend health and device status without exposing secrets.
- MCP tool list and safe device-info call work through server-side routes.
- Sensitive tool invocation requires an explicit UI confirmation and remains subject to Android permissions/approval.
- Arabic/English layouts work on mobile and desktop, including RTL.
- Frontend lint/typecheck/tests and Go tests pass; no `momken-build` wrapper is used.
