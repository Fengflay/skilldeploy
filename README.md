# SkillDeploy

Claude Code Skill Marketplace + Deployment Platform

A commercial platform for browsing, bundling, and deploying Claude Code skills to remote servers. Like ClawHub, but with built-in deployment capabilities.

## Key Features

- **Skill Marketplace** — Browse, search (vector search), and manage Claude Code skills
- **Skill Packs** — Pre-configured skill bundles for common use cases (Web Dev, DevOps, AI, etc.)
- **Multi-mode Deployment** — Deploy skills via SSH, Docker, or Agent
- **Device Management** — Monitor and manage Claude Code environments across multiple machines
- **Skill Aggregation** — Aggregate skills from ClawHub, GitHub, and custom uploads

## Architecture

See [ARCHITECTURE.md](./ARCHITECTURE.md) for full system design.

```
Web Frontend (Next.js)  →  API Layer (tRPC)  →  Core Services
                                                  ├── Skill Registry (PostgreSQL + pgvector)
                                                  ├── Deployment Engine (Go)
                                                  └── Billing (Stripe)
                                                        │
                                              ┌─────────┼─────────┐
                                              SSH     Docker     Agent
                                             Target   Target    Target
```

## Tech Stack

| Component | Technology |
|-----------|-----------|
| Monorepo | Turborepo + pnpm |
| Frontend | Next.js 15, TypeScript, Tailwind CSS, shadcn/ui |
| API | tRPC |
| Deployment Engine | Go |
| Agent | Go (single binary) |
| Database | PostgreSQL + pgvector |
| Cache / Queue | Redis + BullMQ |
| ORM | Prisma |
| Auth | NextAuth.js (GitHub OAuth) |
| Storage | S3 / MinIO |
| Billing | Stripe |

## Project Structure

```
skilldeploy/
├── apps/
│   ├── web/                 # Next.js frontend + API
│   ├── deploy-engine/       # Go deployment microservice
│   └── agent/               # Go agent for target machines
├── packages/
│   ├── db/                  # Prisma schema + migrations
│   ├── shared/              # Shared types and utilities
│   └── sdk/                 # Public SDK
└── docker/                  # Docker Compose configs
```

## Getting Started

### Prerequisites

- Node.js >= 20
- pnpm >= 10
- Go >= 1.21
- Docker & Docker Compose
- PostgreSQL 16+ (or use Docker)

### Setup

```bash
# Install dependencies
pnpm install

# Start infrastructure (PostgreSQL + Redis)
docker compose -f docker/docker-compose.dev.yml up -d

# Run database migrations
pnpm db:migrate

# Start development
pnpm dev
```

## Deployment Modes

### SSH Deployment
Direct remote installation via SSH. Provide credentials, select a skill pack, and the platform handles the rest.

### Docker Deployment
Generate a Dockerfile and docker-compose.yml pre-configured with your selected skills. Pull and run.

### Agent Deployment
Install a lightweight Go agent on the target machine. Manage skills remotely through the web console via WebSocket.

## License

Proprietary - All rights reserved.
