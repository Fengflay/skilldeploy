# SkillDeploy Architecture

## System Overview

```
                    ┌──────────────────────────┐
                    │      Web Frontend        │
                    │    Next.js App Router     │
                    │                          │
                    │  Marketplace │ Packs      │
                    │  Deploy Console │ Dashboard│
                    └──────────┬───────────────┘
                               │
                    ┌──────────▼───────────────┐
                    │       API Layer           │
                    │   Next.js API Routes      │
                    │  (Auth/Skills/Deploy/Pay) │
                    └──────────┬───────────────┘
                               │
              ┌────────────────┼────────────────┐
              │                │                │
    ┌─────────▼──────┐ ┌──────▼───────┐ ┌──────▼──────┐
    │ Skill Registry │ │  Deployment  │ │  Billing    │
    │   Service      │ │   Engine     │ │  Service    │
    │                │ │   (Go)       │ │  (Stripe)   │
    │ - Aggregator   │ │              │ └─────────────┘
    │ - Vector Search│ │ - SSH Provider│
    │ - Upload/CRUD  │ │ - Docker Gen  │
    └───────┬────────┘ │ - Agent Mgmt  │
            │          └──────┬────────┘
            │                 │
    ┌───────▼─────────────────▼────────┐
    │          Data Layer              │
    │  PostgreSQL   Redis    S3/MinIO  │
    │  + pgvector   Cache    Storage   │
    │               + Queue            │
    └──────────────────┬───────────────┘
                       │
         ┌─────────────┼─────────────┐
         │             │             │
    ┌────▼───┐   ┌─────▼───┐  ┌─────▼────┐
    │  SSH   │   │ Docker  │  │  Agent   │
    │ Target │   │ Target  │  │  Target  │
    └────────┘   └─────────┘  └──────────┘
```

## Core Modules

### 1. Skill Marketplace

Responsibilities:
- Vector semantic search (pgvector embeddings)
- Category browsing (Dev Tools / DevOps / Data Science / Productivity)
- Skill detail pages (README, usage, ratings, install count)
- Aggregation from ClawHub API + GitHub (cron job)
- Custom skill upload (SKILL.md format)
- Skill version management (semver)

Data flow:
```
ClawHub API ──┐
GitHub API  ──┼── Aggregator (Cron) ──► PostgreSQL ──► pgvector Search
User Upload ──┘                              │
                                             ▼
                                        S3 Storage
                                    (skill files, assets)
```

### 2. Skill Packs

Bundled skill configurations for common use cases.

Features:
- Official packs (e.g., "Web Fullstack", "DevOps", "AI Dev")
- User-created packs with sharing
- Dependency resolution and conflict detection
- Pack versioning
- Public / Private visibility

Pack structure:
```json
{
  "name": "web-fullstack",
  "version": "1.0.0",
  "description": "Full-stack web development skill pack",
  "skills": [
    { "id": "skill-1", "version": "^2.0.0", "config": {} },
    { "id": "skill-2", "version": "latest" }
  ]
}
```

### 3. Deployment Engine (Go Microservice)

The core differentiator. A Go microservice handling three deployment modes.

#### SSH Deployment Flow
```
User provides SSH credentials
  → Connect to target
  → Pre-flight checks (OS, Node.js, disk space)
  → Install Claude Code (if not present)
  → Deploy selected skills
  → Verify installation
  → Report results
```

#### Docker Deployment Flow
```
User selects skill pack
  → Generate Dockerfile
  → Generate docker-compose.yml
  → Optional: push to user's registry
  → Provide pull/run commands
```

#### Agent Deployment Flow
```
User runs install script on target
  → Agent registers with platform
  → WebSocket persistent connection
  → Web console pushes skill configs
  → Agent executes locally
  → Reports heartbeat + status
```

Engine API:
```
POST   /api/deploy/ssh          # Trigger SSH deployment
POST   /api/deploy/docker       # Generate Docker configs
POST   /api/deploy/agent        # Push config to agent
GET    /api/deploy/:id          # Deployment status
GET    /api/deploy/:id/logs     # Deployment logs (SSE stream)
GET    /api/agents              # List connected agents
WS     /ws/agent                # Agent WebSocket endpoint
WS     /ws/deploy/:id           # Real-time deployment logs
```

### 4. Agent (Go Binary)

Lightweight daemon installed on target machines.

Features:
- Single binary, no dependencies
- Runs as systemd service or daemon
- WebSocket connection to deployment engine
- Receives and executes skill install commands
- Reports heartbeat, system info, installed skills
- Auto-reconnect on connection loss

Agent communication protocol:
```json
// Agent → Server: Heartbeat
{ "type": "heartbeat", "agent_id": "xxx", "status": "online", "system_info": {...}, "installed_skills": [...] }

// Server → Agent: Install skills
{ "type": "install", "job_id": "xxx", "skills": [...] }

// Agent → Server: Job progress
{ "type": "progress", "job_id": "xxx", "step": "installing", "log": "..." }

// Agent → Server: Job result
{ "type": "result", "job_id": "xxx", "status": "success", "details": {...} }
```

### 5. Device Management

- Register and manage target machines
- Per-device skill inventory and versions
- Deployment history and logs
- Real-time status monitoring (heartbeat in Agent mode)
- Batch deployment to multiple devices

### 6. User System & Billing

Plans:
- **Free**: 5 devices, basic skill packs
- **Pro**: Unlimited devices, all skill packs, priority support
- **Enterprise**: Self-hosted, SSO, API access

## Database Schema

```sql
-- User System
CREATE TABLE users (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  github_id     BIGINT UNIQUE NOT NULL,
  email         TEXT NOT NULL,
  name          TEXT NOT NULL,
  avatar_url    TEXT,
  plan          TEXT DEFAULT 'free',
  created_at    TIMESTAMPTZ DEFAULT NOW(),
  updated_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE organizations (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name          TEXT NOT NULL,
  slug          TEXT UNIQUE NOT NULL,
  owner_id      UUID REFERENCES users(id),
  created_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE api_keys (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id       UUID REFERENCES users(id),
  name          TEXT NOT NULL,
  key_hash      TEXT NOT NULL,
  scope         TEXT[] DEFAULT '{}',
  last_used_at  TIMESTAMPTZ,
  created_at    TIMESTAMPTZ DEFAULT NOW()
);

-- Skill System
CREATE TABLE skills (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name          TEXT NOT NULL,
  slug          TEXT UNIQUE NOT NULL,
  source_type   TEXT NOT NULL,  -- 'clawhub' | 'github' | 'custom'
  source_url    TEXT,
  description   TEXT,
  content_md    TEXT NOT NULL,
  category      TEXT NOT NULL,
  tags          TEXT[] DEFAULT '{}',
  embedding     vector(1536),
  downloads     INTEGER DEFAULT 0,
  stars         INTEGER DEFAULT 0,
  version       TEXT NOT NULL DEFAULT '1.0.0',
  author_id     UUID REFERENCES users(id),
  created_at    TIMESTAMPTZ DEFAULT NOW(),
  updated_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE skill_versions (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  skill_id      UUID REFERENCES skills(id) ON DELETE CASCADE,
  version       TEXT NOT NULL,
  content_md    TEXT NOT NULL,
  changelog     TEXT,
  created_at    TIMESTAMPTZ DEFAULT NOW(),
  UNIQUE(skill_id, version)
);

CREATE TABLE skill_reviews (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  skill_id      UUID REFERENCES skills(id) ON DELETE CASCADE,
  user_id       UUID REFERENCES users(id),
  rating        INTEGER CHECK (rating >= 1 AND rating <= 5),
  comment       TEXT,
  created_at    TIMESTAMPTZ DEFAULT NOW()
);

-- Skill Packs
CREATE TABLE skill_packs (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  name          TEXT NOT NULL,
  slug          TEXT UNIQUE NOT NULL,
  description   TEXT,
  is_official   BOOLEAN DEFAULT FALSE,
  visibility    TEXT DEFAULT 'public',  -- 'public' | 'private'
  creator_id    UUID REFERENCES users(id),
  version       TEXT DEFAULT '1.0.0',
  created_at    TIMESTAMPTZ DEFAULT NOW(),
  updated_at    TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE skill_pack_items (
  id            UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  pack_id       UUID REFERENCES skill_packs(id) ON DELETE CASCADE,
  skill_id      UUID REFERENCES skills(id) ON DELETE CASCADE,
  config_override JSONB DEFAULT '{}',
  sort_order    INTEGER DEFAULT 0,
  UNIQUE(pack_id, skill_id)
);

-- Deployment System
CREATE TABLE devices (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID REFERENCES users(id),
  name            TEXT NOT NULL,
  hostname        TEXT,
  ip              TEXT,
  deploy_method   TEXT NOT NULL,  -- 'ssh' | 'docker' | 'agent'
  agent_token     TEXT UNIQUE,
  status          TEXT DEFAULT 'offline',  -- 'online' | 'offline' | 'deploying'
  os_info         JSONB DEFAULT '{}',
  claude_version  TEXT,
  last_heartbeat  TIMESTAMPTZ,
  created_at      TIMESTAMPTZ DEFAULT NOW(),
  updated_at      TIMESTAMPTZ DEFAULT NOW()
);

CREATE TABLE deployments (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  device_id       UUID REFERENCES devices(id),
  pack_id         UUID REFERENCES skill_packs(id),
  user_id         UUID REFERENCES users(id),
  deploy_method   TEXT NOT NULL,
  status          TEXT DEFAULT 'pending',  -- 'pending' | 'running' | 'success' | 'failed'
  config          JSONB DEFAULT '{}',
  logs_url        TEXT,
  error_message   TEXT,
  started_at      TIMESTAMPTZ,
  completed_at    TIMESTAMPTZ,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Billing
CREATE TABLE subscriptions (
  id              UUID PRIMARY KEY DEFAULT gen_random_uuid(),
  user_id         UUID REFERENCES users(id),
  stripe_id       TEXT UNIQUE,
  plan            TEXT NOT NULL,
  status          TEXT NOT NULL,
  current_period_end TIMESTAMPTZ,
  created_at      TIMESTAMPTZ DEFAULT NOW()
);

-- Indexes
CREATE INDEX idx_skills_embedding ON skills USING ivfflat (embedding vector_cosine_ops);
CREATE INDEX idx_skills_category ON skills (category);
CREATE INDEX idx_skills_slug ON skills (slug);
CREATE INDEX idx_devices_user ON devices (user_id);
CREATE INDEX idx_deployments_device ON deployments (device_id);
CREATE INDEX idx_deployments_user ON deployments (user_id);
```

## API Design

### Next.js tRPC Routers

```
skillRouter
  ├── list          # Paginated skill list with filters
  ├── search        # Vector semantic search
  ├── getBySlug     # Skill detail
  ├── create        # Upload custom skill
  ├── update        # Edit skill
  └── delete        # Remove skill

packRouter
  ├── list          # List packs
  ├── getBySlug     # Pack detail with skills
  ├── create        # Create pack
  ├── update        # Edit pack
  ├── addSkill      # Add skill to pack
  └── removeSkill   # Remove skill from pack

deployRouter
  ├── create        # Trigger deployment
  ├── getStatus     # Deployment status
  ├── getLogs       # Deployment logs
  └── cancel        # Cancel deployment

deviceRouter
  ├── list          # List user devices
  ├── register      # Register new device
  ├── getStatus     # Device status
  ├── getSkills     # Installed skills on device
  └── remove        # Remove device

authRouter
  ├── getSession    # Current session
  └── getApiKeys    # API key management
```

### Deploy Engine HTTP API (Go)

```
POST   /api/v1/deploy/ssh          # SSH deployment
POST   /api/v1/deploy/docker       # Docker config generation
POST   /api/v1/deploy/agent-push   # Push to agent
GET    /api/v1/deploy/:id          # Deployment status
GET    /api/v1/deploy/:id/logs     # Log stream (SSE)
POST   /api/v1/agents/verify       # Verify agent connection
GET    /api/v1/agents/:id/status   # Agent status
GET    /api/v1/health              # Health check
```

## Security Considerations

- SSH credentials encrypted at rest, never stored long-term (session-only)
- Agent tokens are randomly generated, one-time use for registration
- All agent communication over WSS (WebSocket Secure)
- API keys hashed with bcrypt
- Rate limiting on all public endpoints
- RBAC for organization-level access control

## Implementation Phases

### Phase 1 — MVP
- Project scaffold (Turborepo + Next.js + Prisma + PostgreSQL)
- GitHub OAuth authentication
- Basic skill marketplace (list, search, detail)
- Skill packs CRUD
- SSH deployment (core feature)
- Basic dashboard

### Phase 2 — Enhancement
- Vector search with pgvector
- ClawHub aggregation (cron sync)
- Docker deployment (Dockerfile generation)
- Enhanced device management

### Phase 3 — Agent + Monetization
- Go agent development
- Agent deployment mode
- Stripe billing integration
- Marketing landing page

### Phase 4 — Scale
- Enterprise features (SSO, multi-tenant, RBAC)
- Public API / SDK
- Community features (reviews, stars, trending)
- CI/CD pipeline
