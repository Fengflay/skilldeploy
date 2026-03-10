# SkillDeploy Architecture V2 — Refined Design

> V1 review identified critical issues: unclear control plane boundary, contract drift between TS/Go,
> mixed bounded contexts in data model, and over-engineered MVP. This document captures the corrected
> architecture after review.

---

## Guiding Principles

1. **Web = Control Plane** — All user-facing logic, CRUD, auth, billing, orchestration live here.
2. **Engine = Execution Plane** — Stateless worker. Receives jobs from Web, executes long-running tasks (SSH, Docker artifact generation, Agent WebSocket), reports back.
3. **Agent = Remote Executor** — Dumb daemon. Does not hold business rules. Only accepts a fully-resolved manifest and executes it locally.
4. **DeploymentManifest is the core model** — Packs, loose skill selection, templates are all just *sources* that produce a manifest. The manifest is what gets deployed.
5. **Async-first task model** — Web creates job → persists → triggers Engine → subscribes/polls status. Web never blocks waiting for Engine to finish.
6. **Single contract source** — OpenAPI for Web↔Engine HTTP; JSON Schema event envelope for Engine↔Agent WebSocket. TS and Go types are *generated* from contracts, never hand-written.
7. **PostgreSQL-only MVP** — No Redis, no BullMQ, no S3, no Stripe, no pgvector until proven necessary.

---

## System Boundary Diagram

```
┌─────────────────────────────────────────────────────────────┐
│                        USERS                                │
│                    (Browser / CLI)                           │
└────────────────────────┬────────────────────────────────────┘
                         │ HTTPS
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                  CONTROL PLANE                              │
│                   apps/web                                  │
│                 (Next.js + tRPC)                             │
│                                                             │
│  Responsibilities:                                          │
│  - Authentication (GitHub OAuth)                            │
│  - Skill marketplace CRUD                                   │
│  - Skill pack management                                    │
│  - DeploymentManifest creation                              │
│  - DeploymentJob orchestration (create, cancel, poll)       │
│  - Device registration                                      │
│  - Billing / plan gating                                    │
│  - User dashboard / UI                                      │
│                                                             │
│  Owns: PostgreSQL read/write for all domain models          │
└────────────────────────┬────────────────────────────────────┘
                         │ Internal HTTP (OpenAPI contract)
                         │ Auth: internal bearer token + allowlist
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                 EXECUTION PLANE                             │
│                   apps/engine                               │
│                     (Go)                                    │
│                                                             │
│  Responsibilities:                                          │
│  - Execute SSH deployments (connect, preflight, install)    │
│  - Generate Docker artifacts (Dockerfile, docker-compose)   │
│  - Manage Agent WebSocket connections                       │
│  - Push manifests to connected Agents                       │
│  - Stream deployment logs back to Web (SSE/WebSocket)       │
│  - Report job status transitions                            │
│                                                             │
│  Does NOT own:                                              │
│  - User auth, billing, skill CRUD, pack management          │
│  - Database writes (except job status updates via callback) │
│                                                             │
│  Stateless: can be horizontally scaled                      │
└────────────────────────┬────────────────────────────────────┘
                         │ WebSocket (JSON Schema event envelope)
                         ▼
┌─────────────────────────────────────────────────────────────┐
│                  REMOTE EXECUTOR                            │
│                   apps/agent                                │
│                   (Go binary)                               │
│                                                             │
│  Responsibilities:                                          │
│  - Connect to Engine via WebSocket                          │
│  - Authenticate with enrollment token                       │
│  - Receive resolved DeploymentManifest                      │
│  - Execute skill install/uninstall/update locally           │
│  - Report heartbeat + system info + installed skills        │
│  - Report job progress and result                           │
│                                                             │
│  Does NOT know about:                                       │
│  - Marketplace, billing, pack management, user identity     │
│  - Business rules — it just executes what it's told         │
└─────────────────────────────────────────────────────────────┘
```

---

## Internal Communication

### Web → Engine (OpenAPI)

Single contract defined in `packages/contract/openapi.yaml`.
Both sides generate types from this spec:
- TypeScript: `openapi-typescript` → typed fetch client
- Go: `oapi-codegen` → server stubs + request/response structs

Auth: internal bearer token (env `ENGINE_INTERNAL_TOKEN`), Engine validates on every request.
MVP: direct HTTP call. Future: can swap to message queue without changing contract.

```
POST /jobs/ssh          — Create SSH deployment job
POST /jobs/docker       — Create Docker artifact generation job
POST /jobs/agent-push   — Create agent push job
GET  /jobs/{id}/status  — Poll job status
GET  /jobs/{id}/logs    — SSE log stream
GET  /health            — Health check
```

### Engine ↔ Agent (WebSocket + JSON Schema)

NOT OpenAPI. Uses a typed event envelope pattern defined in `packages/contract/schemas/agent-events.json`.

```json
{
  "type": "string (event type)",
  "version": "1",
  "timestamp": "ISO8601",
  "payload": { ... }
}
```

Event types:

| Direction | Event | Payload |
|-----------|-------|---------|
| Agent → Engine | `heartbeat` | system info, installed skills |
| Agent → Engine | `job.progress` | job_id, step, log line |
| Agent → Engine | `job.result` | job_id, status, details |
| Engine → Agent | `job.execute` | job_id, resolved manifest |
| Engine → Agent | `job.cancel` | job_id |

---

## Data Model — Bounded Contexts

### Target Structure

```
packages/db/prisma/schema.prisma
├── Identity domain:  User, Organization, OrganizationMember, ApiKey
├── Catalog domain:   Skill, SkillVersion, SkillReview, SkillPack, SkillPackItem
└── Fleet domain:     Device, DeviceEnrollment, DeploymentManifest,
                      DeploymentTarget, DeploymentJob
```

### Core Entities

#### Identity Domain

```
User
  id, githubId, email, name, avatarUrl, plan

Organization
  id, name, slug, ownerId

OrganizationMember
  id, organizationId, userId, role

ApiKey
  id, userId, name, keyHash, scope[], lastUsedAt
```

#### Catalog Domain

```
Skill
  id, name, slug, sourceType (clawhub|github|custom), sourceUrl,
  description, contentMd, category, tags[], version,
  downloads, stars, authorId

SkillVersion
  id, skillId, version, contentMd, changelog
  UNIQUE(skillId, version)

SkillReview
  id, skillId, userId, rating, comment

SkillPack
  id, name, slug, description, isOfficial, visibility (public|private),
  creatorId, version

SkillPackItem
  id, packId, skillId, configOverride (JSON), sortOrder
  UNIQUE(packId, skillId)
```

#### Fleet Domain

```
Device
  id, userId, name, hostname, ip, os, arch,
  claudeVersion, status (online|offline), lastHeartbeat
  — Pure hardware/identity record. No credentials here.

DeviceEnrollment
  id, deviceId (nullable — set after successful enrollment),
  token (hashed), status (pending|used|revoked|expired),
  createdBy, createdAt, usedAt, expiresAt
  — Separate lifecycle. Token is one-time use. Supports rotation and audit.

DeploymentManifest
  id, source (pack|custom|template), sourceId (nullable — packId if from pack),
  skills[] (JSON array of {skillId, version, contentMd, config}),
  resolvedAt, createdBy
  — The core model. Immutable snapshot of what should be deployed.
  — Pack, loose skill selection, and templates all produce a manifest.

DeploymentTarget
  type (device_ssh|device_agent|docker_registry|local_download),
  deviceId (nullable), config (JSON — SSH creds, registry URL, etc.)
  — Abstraction over "where to deploy". Docker has no device.

DeploymentJob
  id, manifestId, targetId, triggeredBy,
  status (pending|running|succeeded|failed|cancelled),
  engineJobId (correlation ID for Engine),
  logs (text or URL), errorMessage,
  createdAt, startedAt, completedAt
  — The execution record. Web creates it, Engine updates status.
```

### Deployment Job State Machine

```
                  ┌──────────┐
                  │ pending  │
                  └────┬─────┘
                       │ Engine picks up job
                       ▼
                  ┌──────────┐
            ┌─────│ running  │─────┐
            │     └────┬─────┘     │
            │          │           │
            ▼          ▼           ▼
     ┌───────────┐ ┌────────┐ ┌───────────┐
     │ cancelled │ │succeeded│ │  failed   │
     └───────────┘ └────────┘ └───────────┘
```

**State transition rules:**
- `pending → running` : Only Engine (when it starts processing)
- `running → succeeded` : Only Engine (on completion)
- `running → failed` : Only Engine (on error)
- `pending → cancelled` : Web (user cancels before Engine picks up)
- `running → cancelled` : Web requests → Engine acknowledges → Engine sets cancelled

No other transitions are valid. No state can transition backwards.

---

## Project Structure (Target)

```
skilldeploy/
├── apps/
│   ├── web/                     # Control Plane (Next.js)
│   │   ├── src/
│   │   │   ├── app/             # Pages (marketplace, packs, deploy, devices, dashboard)
│   │   │   ├── components/
│   │   │   ├── lib/
│   │   │   │   ├── trpc/        # tRPC routers (user-facing API)
│   │   │   │   └── engine/      # Typed HTTP client for Engine (generated from OpenAPI)
│   │   │   └── ...
│   │   └── ...
│   │
│   ├── engine/                  # Execution Plane (Go)
│   │   ├── cmd/server/          # Entry point
│   │   ├── internal/
│   │   │   ├── handler/         # HTTP handlers (generated stubs from OpenAPI)
│   │   │   ├── provider/        # SSH, Docker, Agent execution logic
│   │   │   ├── ws/              # Agent WebSocket manager
│   │   │   └── worker/          # Job claim + execution loop
│   │   ├── go.mod
│   │   └── Dockerfile
│   │
│   └── agent/                   # Remote Executor (Go)
│       ├── cmd/agent/           # Entry point
│       ├── internal/
│       │   ├── ws/              # WebSocket client
│       │   ├── executor/        # Skill install/uninstall logic
│       │   └── health/          # System info + heartbeat
│       ├── install.sh           # Secure installer
│       ├── go.mod
│       └── Dockerfile
│
├── packages/
│   ├── contract/                # Single source of truth
│   │   ├── openapi.yaml         # Web ↔ Engine HTTP API contract
│   │   ├── schemas/
│   │   │   └── agent-events.json  # Engine ↔ Agent WebSocket events
│   │   └── package.json
│   │
│   └── db/                      # Database layer
│       ├── prisma/
│       │   └── schema.prisma    # All domains (identity, catalog, fleet)
│       └── package.json
│
├── docker/
│   └── docker-compose.dev.yml   # PostgreSQL only (MVP)
│
├── Makefile                     # Unified build entry (Go + Node)
├── turbo.json
├── pnpm-workspace.yaml
├── package.json
└── .env.example
```

Key changes from V1:
- `deploy-engine` → `engine`
- Deleted `packages/sdk` (no value until public API is stable)
- Deleted `packages/shared` (replaced by `packages/contract` with codegen)
- Added `packages/contract` (OpenAPI + JSON Schema)
- Added `Makefile` (unified Go + Node build entry)

---

## MVP Scope (What We Actually Build First)

### Include

- GitHub OAuth login
- Skill list + detail page (seeded data, full-text search with `ILIKE`)
- Skill pack CRUD (create, edit, browse)
- DeploymentManifest creation from pack or loose skill selection
- SSH deployment (single machine) — the core feature
- Device registration (manual)
- Deployment job creation + real-time log streaming
- Basic dashboard (deployment history, device list)

### Explicitly Exclude from MVP

- ❌ Redis / BullMQ (use PostgreSQL `FOR UPDATE SKIP LOCKED` for job claims)
- ❌ S3 / MinIO (store skill content in PostgreSQL `text` column)
- ❌ Stripe / billing (use hardcoded plan checks)
- ❌ pgvector / vector search (use PostgreSQL full-text search)
- ❌ ClawHub aggregation (seed data manually)
- ❌ Docker deployment mode (Phase 2)
- ❌ Agent deployment mode (Phase 3)
- ❌ Public SDK

### MVP Job Claim Pattern (PostgreSQL)

```sql
-- Engine worker claims next available job
UPDATE deployment_jobs
SET status = 'running', started_at = NOW(), engine_id = $1
WHERE id = (
  SELECT id FROM deployment_jobs
  WHERE status = 'pending'
  ORDER BY created_at ASC
  LIMIT 1
  FOR UPDATE SKIP LOCKED
)
RETURNING *;
```

---

## Security Notes

### Web ↔ Engine Internal Auth
- `ENGINE_INTERNAL_TOKEN` environment variable, shared secret
- Engine validates `Authorization: Bearer <token>` on every request
- MVP: single token. Future: mTLS or service mesh

### Agent Enrollment
- DeviceEnrollment token is one-time use, hashed in DB
- Token is NOT stored in systemd unit file (V1 bug)
- Agent reads token from a root-only env file (`/etc/skilldeploy/agent.env`, mode 0600)
- After successful enrollment, agent receives a session credential; enrollment token is marked `used`

### SSH Credentials
- Never persisted. Exist only in memory during deployment job execution.
- Passed from Web → Engine in the job payload, encrypted in transit (internal HTTPS)
- Engine discards credentials after job completes

---

## Open Questions (To Resolve Before Implementation)

1. **Engine DB access**: Should Engine write job status directly to PostgreSQL, or call back to Web via HTTP? Direct DB is simpler for MVP but couples Engine to the schema.
2. **Log storage**: Store deployment logs in PostgreSQL `text`, or write to filesystem and reference by URL? Text is simpler but can get large.
3. **Agent reconnection**: On WebSocket disconnect, should Agent retry with backoff? Should Engine buffer commands for offline Agents?
