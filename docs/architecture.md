# Chronos — System Architecture

**Version:** 1.0  
**Status:** Initial Architecture  
**Project:** Chronos

---

## 1. Architecture Overview

Chronos follows a distributed background job processing architecture.

The system separates HTTP request handling from background job execution. The API server accepts requests and manages job records, while independent worker processes consume and execute jobs.

PostgreSQL acts as the primary source of truth for application data. NATS JetStream provides durable message distribution between the API-side publishing process and worker processes.

The frontend communicates with the Go API through HTTP endpoints.

## 2. High-Level Architecture

```text
                   Developer
                       |
                       |
                       v
              Next.js Dashboard
                       |
                       | HTTP / REST
                       v
                  Go API Server
                       |
              +--------+--------+
              |                 |
              v                 v
          PostgreSQL        NATS JetStream
              ^                 |
              |                 |
              |                 v
              |             Go Worker
              |                 |
              |                 v
              |           Job Handler
              |                 |
              +-----------------+
```

This diagram represents the logical flow. The implementation will refine how jobs are persisted, published, acknowledged, and updated.

## 3. Main Components

### 3.1 Next.js Dashboard

The frontend provides an interface for developers and organization owners.

Responsibilities:

- User authentication interface.
- Organization management.
- Project management.
- API key management.
- Job submission and monitoring.
- Job details and execution history.
- Basic worker visibility.

Technology:
- Next.js
- TypeScript
- React

### 3.2 Go API Server

The API server exposes REST endpoints for interacting with Chronos.

Responsibilities:

- Handle HTTP requests.
- Authenticate users.
- Authorize organization and project access.
- Validate incoming data.
- Manage organizations and projects.
- Manage API keys.
- Accept job submissions.
- Persist job information.
- Publish jobs for asynchronous processing.
- Expose job status and execution history.

The API server should not execute long-running background tasks directly.

### 3.3 PostgreSQL

PostgreSQL is the primary database and source of truth.

It stores:

- Users.
- Organizations.
- Organization memberships.
- Projects.
- API keys.
- Jobs.
- Job execution attempts.
- Worker information, where required.

Job records and execution history must remain available even after a job has been processed.

### 3.4 NATS JetStream

NATS JetStream provides durable message streaming and distribution.

Responsibilities:

- Receive published job messages.
- Retain messages according to stream configuration.
- Distribute jobs to worker consumers.
- Support message acknowledgements.
- Allow workers to consume jobs asynchronously.

The initial implementation will use basic publishing and consuming. Advanced delivery guarantees and recovery mechanisms will be developed later.

### 3.5 Go Worker

Workers are independent Go processes responsible for executing background jobs.

Responsibilities:

- Connect to NATS JetStream.
- Consume job messages.
- Identify the job type.
- Retrieve the required handler.
- Execute the handler.
- Record execution results.
- Update job status.
- Handle basic failures and retries.

Multiple worker instances should eventually be able to run simultaneously.

### 3.6 Job Handlers

Job handlers contain the actual implementation of background tasks.

Examples:

- Sending test emails.
- Generating reports.
- Processing images.
- Exporting data.
- Creating notifications.

A worker receives a job and invokes the appropriate handler based on its registered job type.

HTTP handlers and job handlers are separate components with different responsibilities.

### 3.7 Configuration

Application configuration is loaded from environment variables.

Examples:

- Database connection URL.
- NATS connection URL.
- API server port.
- JWT signing secret.
- Environment mode.

Sensitive configuration must not be committed to source control.

## 4. Initial Request Flow

When a developer submits a job:

1. The developer sends an HTTP request to the Go API.
2. The API authenticates the request.
3. The API verifies project access and validates the job.
4. The API stores the job in PostgreSQL.
5. The API publishes a corresponding message to NATS JetStream.
6. A worker consumes the message.
7. The worker identifies the job type.
8. The worker invokes the corresponding job handler.
9. The worker records the execution result in PostgreSQL.
10. The dashboard retrieves the updated job status.

**Important reliability limitation:** In Level 1, database persistence and message publishing are separate operations. A failure between these operations can leave a persisted job that was not published. Level 2 will address this using the transactional outbox pattern.

## 5. Initial Data Model

The initial database will contain the following main entities:

| Entity | Purpose |
|---|---|
| Users | Stores user account information |
| Organizations | Represents customer organizations |
| Organization Members | Connects users to organizations and roles |
| Projects | Represents individual projects within organizations |
| API Keys | Stores hashed project-level API credentials |
| Jobs | Stores job definitions, payloads and statuses |
| Job Attempts | Stores individual execution attempts |
| Workers | Stores basic worker information and status |

Relationships will be defined through PostgreSQL primary keys and foreign keys.

## 6. Authentication and Authorization

Chronos will support two authentication contexts:

### Dashboard Authentication

Used by users accessing the dashboard and management APIs.

Responsibilities:

- Verify user identity.
- Maintain authenticated sessions.
- Enforce organization and project permissions.

### API Key Authentication

Used by external applications submitting jobs programmatically.

Responsibilities:

- Identify the associated project.
- Validate the API key.
- Enforce project-level permissions.

Authentication verifies identity. Authorization determines what that identity is allowed to do.

## 7. Job Execution Model

A job contains:

- Unique job identifier.
- Project identifier.
- Job type.
- JSON payload.
- Current status.
- Scheduled execution time, if applicable.
- Attempt count.
- Maximum allowed attempts.
- Creation and update timestamps.

The worker uses the job type to locate the corresponding registered handler.

Example:

```text
email.send       -> EmailHandler
report.generate  -> ReportHandler
image.process    -> ImageHandler
```

Handlers receive the job payload and execute the requested operation.

## 8. Deployment Architecture — Level 1

The local development environment will use Docker Compose.

Expected services:

- PostgreSQL.
- NATS with JetStream enabled.
- Go API.
- Go Worker.
- Next.js frontend.

The API and worker should be independently runnable.

## 9. Reliability Boundaries

Level 1 will implement:

- Basic message publishing and consumption.
- Basic worker execution.
- Job status tracking.
- Execution attempt recording.
- Basic retry behaviour.
- Basic delayed scheduling.
- Basic graceful shutdown.

Level 2 will improve reliability through:

- Transactional outbox.
- Robust idempotency.
- Duplicate-delivery protection.
- Exponential backoff with jitter.
- Lease-based recovery.
- Dedicated dead-letter handling.
- Stronger crash recovery.
- Distributed worker coordination.

The system must not claim exactly-once execution of arbitrary external side effects. At-least-once delivery can result in duplicate execution, so handlers may eventually need idempotent behaviour.

## 10. Architecture Principles

Chronos will follow these principles:

1. Separation of concerns.
2. API and worker process independence.
3. PostgreSQL as the source of truth.
4. Asynchronous background processing.
5. Explicit job lifecycle and state transitions.
6. Secure tenant isolation.
7. Testable and maintainable components.
8. Incremental reliability improvements.

---

**Document:** Chronos System Architecture  
**Version:** 1.0