# Chronos

**A distributed background job processing platform built with Go.**

Chronos is a developer-focused platform for submitting, managing, executing, and monitoring background jobs asynchronously.

It separates job submission from job execution using independent Go worker processes and NATS JetStream.

> **Development status:** Early development — Level 1 implementation in progress.

## Overview

Applications frequently need to perform time-consuming operations such as:

- Sending emails.
- Generating reports.
- Processing images.
- Exporting data.
- Sending notifications.

Executing these operations directly inside HTTP requests can lead to slow responses, request timeouts, and scalability problems.

Chronos aims to solve this by allowing developers to submit jobs through an API and execute them asynchronously using independent workers.

## Architecture

```text
              Developer
                  |
                  v
           Next.js Dashboard
                  |
                  v
              Go API
                  |
             PostgreSQL
                  |
             NATS JetStream
                  |
                  v
              Go Worker
                  |
                  v
             Job Handler
```

PostgreSQL stores application and job data, while NATS JetStream distributes work to independent workers.

## Technology Stack

| Technology | Purpose |
|---|---|
| Go | Backend API and worker processes |
| Next.js | Web dashboard |
| TypeScript | Frontend development |
| PostgreSQL | Primary database |
| NATS JetStream | Durable message distribution |
| Docker | Containerization |
| Docker Compose | Local development environment |

## Planned Features

- User authentication.
- Organization and project management.
- Project-level API keys.
- REST API for job submission.
- Asynchronous job execution.
- Independent Go workers.
- Built-in job handlers.
- Execution history.
- Basic retries.
- Delayed job execution.
- Job monitoring dashboard.
- Local Docker Compose deployment.

## Project Structure

```text
chronos/
├── cmd/
│   ├── api/
│   └── worker/
│
├── internal/
│   ├── api/
│   ├── auth/
│   ├── apikeys/
│   ├── config/
│   ├── database/
│   ├── jobhandlers/
│   ├── jobs/
│   ├── organizations/
│   ├── projects/
│   └── workers/
│
├── migrations/
├── docs/
├── web/
├── .env.example
├── .gitignore
├── Dockerfile
├── docker-compose.yml
├── go.mod
└── README.md
```

## Documentation

- [Product Requirements](docs/requirements.md)
- [System Architecture](docs/architecture.md)

## Development Roadmap

### Level 1 — Core Platform

- Backend foundation.
- Authentication and authorization.
- Organization and project management.
- API key management.
- Job submission and retrieval.
- NATS integration.
- Go worker execution.
- Basic retry and delayed execution.
- Next.js dashboard.
- Local containerized deployment.

### Level 2 — Reliability and Distributed Systems

- Transactional outbox pattern.
- Robust idempotency.
- Duplicate-delivery protection.
- Advanced retry strategies.
- Lease-based worker recovery.
- Dead-letter queue management.
- Stronger graceful shutdown.
- Distributed worker reliability and testing.

### Future Improvements

- Customer worker SDK.
- Advanced scheduling.
- Billing and usage tracking.
- Advanced observability.
- Cloud-native deployment.
- Horizontal scaling improvements.

## Current Status

Chronos is currently in its foundation and architecture phase.

The implementation will proceed incrementally, with concepts studied and understood before introducing each major technology.

## Engineering Principles

- Understand before implementing.
- Keep components independently testable.
- Avoid unnecessary abstractions.
- Design for failure, not just the happy path.
- Document important architectural decisions.
- Prioritize correctness before optimization.

## License

License not yet selected.