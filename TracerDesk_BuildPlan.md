# TracerDesk — Complete Technical Specification & 14-Week Build Plan

> **Purpose of this document:** This is the single source of truth for the TracerDesk project.
> It contains the complete system design, architectural decisions, service contracts, data models,
> phase-by-phase build plan, and logic flows. No code is included — this document defines
> *what* to build and *why*, not *how* to write it. Feed this to your IDE as persistent context.

---

## Table of Contents

1. [Project Mission & Philosophy](#1-project-mission--philosophy)
2. [Design Principles](#2-design-principles)
3. [High-Level System Architecture](#3-high-level-system-architecture)
4. [Technology Stack — Every Decision Justified](#4-technology-stack--every-decision-justified)
5. [Complete Directory Structure](#5-complete-directory-structure)
6. [Data Models & Domain Objects](#6-data-models--domain-objects)
7. [Service Architecture — Deep Dive](#7-service-architecture--deep-dive)
8. [API Contract Design](#8-api-contract-design)
9. [Database Schema Design](#9-database-schema-design)
10. [Inter-Service Communication Flows](#10-inter-service-communication-flows)
11. [The Rule Engine — Logic Specification](#11-the-rule-engine--logic-specification)
12. [The ML Service — Model & Feature Specification](#12-the-ml-service--model--feature-specification)
13. [The Sanctions Engine — Data & Sync Specification](#13-the-sanctions-engine--data--sync-specification)
14. [The SAR Generator — Prompt & Audit Specification](#14-the-sar-generator--prompt--audit-specification)
15. [Frontend Architecture — HTMX Flow Specification](#15-frontend-architecture--htmx-flow-specification)
16. [CLI Architecture — Specification](#16-cli-architecture--specification)
17. [Infrastructure & Deployment](#17-infrastructure--deployment)
18. [Phase-by-Phase 14-Week Build Plan](#18-phase-by-phase-14-week-build-plan)
19. [Security Model](#19-security-model)
20. [Known Limitations — Documented Honestly](#20-known-limitations--documented-honestly)

---

## 1. Project Mission & Philosophy

### What TracerDesk Is

TracerDesk is an open-source cryptocurrency AML (Anti-Money Laundering) investigation workspace.
It collapses the fragmented manual workflow that compliance analysts at mid-tier VASPs currently
endure — tab-switching between blockchain explorers, sanctions databases, KYC portals, and
spreadsheets — into a single, unified interface.

A compliance analyst pastes one wallet address. Within 60 seconds they receive:
- Complete on-chain transaction history with statistical profiling
- Rule-based red flag detection across seven financial crime typologies
- Machine learning risk classification with explainable feature attribution
- Automated screening against three government-published sanctions lists
- An interactive wallet network graph (3 hops) with click-to-drill navigation
- An AI-generated Suspicious Activity Report (SAR) draft following FCA/FIU-IND format

### Who This Is Built For

**Primary:** Compliance analysts at Indian FIU-registered VASPs who do not have access to
enterprise tools like Chainalysis (priced at $50,000+/year per seat). India has 49 registered
VASPs as of 2025. Most operate with manual, disconnected workflows.

**Secondary:** Independent blockchain investigators, financial crime researchers, compliance
students, and open-source contributors who want a transparent alternative to opaque proprietary tools.

### Why Open Source

Chainalysis has been publicly criticised by the professional community for opacity — "no methods,
no scientific evidence" for its risk scores. TracerDesk's core design principle is the opposite:
every red flag shows exactly which rule triggered it, every ML classification shows its top
contributing features, every SAR draft shows exactly what input data it was generated from.
Open source enforces this transparency structurally.

### The Problem in Numbers

- $5.1 billion in AML fines across the crypto industry in 2024
- Crypto-specific AML fines surged 417% in H1 2025 (OKX $504M, KuCoin $300M)
- Average analyst time per alert: 45 minutes to 3 hours in fragmented workflows
- 33% of crypto investigations in 2025 span more than three blockchains
- 51% of compliance teams report alert fatigue from false positives as their primary operational challenge

---

## 2. Design Principles

These principles are not aspirational. They are constraints. Every architectural decision
must be evaluated against them.

### Principle 1 — Show Your Work
Every output produced by the system must be traceable to its input. Risk scores must cite
which rule or feature caused them. SAR drafts must cite which data points they drew from.
No black boxes, ever. This is TracerDesk's primary differentiator from commercial tools.

### Principle 2 — Human in the Loop, Always
The system produces decision support, not decisions. Every SAR draft carries a mandatory,
unremovable disclaimer. Every ML classification includes a caveat about its training scope.
The system is designed to make the analyst faster and better-informed, not to replace judgment.

### Principle 3 — Fail Explicitly, Not Silently
If Etherscan is rate-limited, the system says so clearly. If the ML model cannot classify
a wallet because its features are out of distribution, it says so. If the Groq API is
unavailable, the investigation completes without a SAR draft rather than blocking.
Partial results with clear error states are better than complete failures.

### Principle 4 — Zero Unnecessary Dependencies
Every library, framework, and external service must justify its inclusion. The rule engine
has no external dependencies. The Go backend avoids framework bloat. The frontend is two
static files. Fewer dependencies means fewer vulnerabilities, fewer breaking changes,
and faster cold starts.

### Principle 5 — Performance is a Feature, Not a Metric
Concurrent API calls in Go are not an optimisation — they are the correct architecture
for an I/O-bound investigation workflow. The user should not wait 4 seconds for a result
that could arrive in 400ms with proper concurrency.

### Principle 6 — The ML Service Contract Is Sacred
The Python ML microservice exposes exactly one endpoint: `POST /classify`. Its input
schema (WalletProfile features JSON) and output schema (MLResult JSON) are permanently
fixed. The internal implementation — the model architecture, training data, inference
pipeline — is intentionally invisible to the Go backend. This contract is what enables
the modular ML upgrade path: swap the internals from XGBoost to a Heterogeneous Temporal
GNN without changing a single line of Go code. Never break this contract. Never let
Go know what lives inside the Python service.

---

## 3. High-Level System Architecture

### System Context Diagram

```
┌─────────────────────────────────────────────────────────────────────┐
│                         EXTERNAL WORLD                              │
│                                                                     │
│  ┌──────────────┐  ┌──────────────┐  ┌────────────────────────┐   │
│  │ Etherscan API│  │Blockchair API│  │  Groq API (Llama3 LLM) │   │
│  │  (ETH data)  │  │  (BTC data)  │  │  (SAR draft generation)│   │
│  └──────┬───────┘  └──────┬───────┘  └───────────┬────────────┘   │
│         │                 │                        │                │
│  ┌──────┴─────────────────┴────────────────────────┴───────────┐   │
│  │                     SANCTIONS SOURCES                        │   │
│  │  OFAC SDN XML    UN Consolidated XML    EU Financial XML     │   │
│  └──────────────────────────────┬───────────────────────────────┘   │
└─────────────────────────────────┼───────────────────────────────────┘
                                  │ (all external calls from Go backend)
┌─────────────────────────────────┼───────────────────────────────────┐
│                      TRACERDESK SYSTEM                              │
│                                 │                                   │
│  ┌──────────────────────────────▼────────────────────────────────┐  │
│  │                    Go Backend (Chi Router)                    │  │
│  │  Port 8080 — Serves API routes AND HTML templates via HTMX   │  │
│  │                                                               │  │
│  │  ┌─────────────┐  ┌──────────────┐  ┌────────────────────┐  │  │
│  │  │  Blockchain  │  │  Sanctions   │  │   SAR Generator    │  │  │
│  │  │   Service    │  │   Service    │  │     Service        │  │  │
│  │  └──────┬──────┘  └──────┬───────┘  └────────┬───────────┘  │  │
│  │         │                │                    │               │  │
│  │  ┌──────▼────────────────▼────────────────────▼───────────┐  │  │
│  │  │           Concurrent Investigation Orchestrator         │  │  │
│  │  │        (errgroup — all services run in parallel)        │  │  │
│  │  └──────────────────────────┬──────────────────────────────┘  │  │
│  │                             │                                  │  │
│  │  ┌──────────────────────────▼──────────────────────────────┐  │  │
│  │  │              html/template Renderer (HTMX)              │  │  │
│  │  └─────────────────────────────────────────────────────────┘  │  │
│  └───────────────────────┬───────────────────────────────────────┘  │
│                          │ HTTP (JSON)    │ subprocess (JSON stdin)  │
│  ┌───────────────────────▼────────┐  ┌───▼─────────────────────┐   │
│  │     Python ML Microservice     │  │   Rust Rule Engine      │   │
│  │        (FastAPI, :8001)        │  │   (compiled binary)     │   │
│  │  POST /classify — fixed schema │  │  7 typology detectors   │   │
│  │  MVP: XGBoost (Elliptic BTC)   │  └─────────────────────────┘   │
│  │  Beast: Heterogeneous GNN      │                                 │
│  │  (swap internals, not contract)│                                 │
│  └───────────────────────┬────────┘
│                          │                                          │
│  ┌───────────────────────▼─────────────────────────────────────┐   │
│  │                    Data Layer                                │   │
│  │   PostgreSQL :5432          Redis :6379                     │   │
│  │   (cases, sanctions,        (blockchain API response cache, │   │
│  │    audit logs, sessions)     rate limit protection)         │   │
│  └─────────────────────────────────────────────────────────────┘   │
│                                                                     │
│  ┌─────────────────────────────────────────────────────────────┐   │
│  │             Go CLI Tool (Cobra + Lipgloss)                   │   │
│  │          Talks to same Go backend via HTTP                   │   │
│  └─────────────────────────────────────────────────────────────┘   │
└─────────────────────────────────────────────────────────────────────┘
```

### Request Lifecycle — Happy Path

```mermaid
sequenceDiagram
    participant A as Analyst (Browser)
    participant G as Go Backend
    participant R as Redis Cache
    participant E as Etherscan API
    participant RS as Rust Rule Engine
    participant ML as Python ML Service
    participant S as Sanctions DB (PostgreSQL)
    participant GR as Groq API

    A->>G: POST /api/investigate (address, chain)
    G->>R: GET cache:eth:{address}
    R-->>G: MISS (not cached)

    par Concurrent goroutines (errgroup)
        G->>E: GET txlist?address={addr}
        E-->>G: transaction array (JSON)
    and
        G->>S: SELECT * FROM sanctioned WHERE address = ?
        S-->>G: sanctions hits (may be empty)
    and
        G->>ML: POST /classify {features}
        ML-->>G: {risk_score, classification, top_features}
    end

    G->>R: SET cache:eth:{address} TTL 3600
    G->>RS: stdin ← WalletProfile JSON
    RS-->>G: stdout → []RedFlag JSON

    G->>G: Build InvestigationResult struct
    G->>G: Render results.html template

    G-->>A: HTML fragment (HTMX swaps into #results)

    A->>G: POST /api/generate-sar (on button click)
    G->>GR: POST /chat/completions (structured prompt + investigation data)
    GR-->>G: SAR narrative text
    G->>S: INSERT INTO sar_audit_log
    G->>G: Render sar_draft.html template
    G-->>A: HTML fragment (SAR draft with disclaimer)
```

### Cache Hit Path (Repeat Investigation)

```mermaid
sequenceDiagram
    participant A as Analyst
    participant G as Go Backend
    participant R as Redis Cache

    A->>G: POST /api/investigate (same address)
    G->>R: GET cache:eth:{address}
    R-->>G: HIT — returns cached WalletProfile
    G->>G: Run Rule Engine + Sanctions Check (fast, local)
    G-->>A: HTML fragment in ~50ms
```

---

## 4. Technology Stack — Every Decision Justified

### Go (Main Backend)
**Version:** 1.22+
**Why Go over Python for the backend:**
You already know Go. Goroutines give genuine concurrency for I/O-bound workloads — all five
investigation services run in parallel via `errgroup`, reducing total latency to the slowest
single call instead of the sum of all calls. Under load from multiple concurrent analysts,
Go's preemptive scheduler maintains throughput where Python's GIL degrades it. Single compiled
binary with no runtime dependencies simplifies deployment.

**Why not Gin or Fiber:**
Chi is the correct choice. It is idiomatic, composable with standard library middleware, and
does not hide Go from you. For a project intended to demonstrate Go competence to fintech
engineers, clean stdlib-adjacent code is more impressive than framework magic. Chi also has
excellent middleware support (CORS, rate limiting, request logging) without bloat.

**Key Go packages:**
- `github.com/go-chi/chi/v5` — router
- `github.com/go-chi/chi/v5/middleware` — request logging, panic recovery, timeout
- `html/template` — template rendering (stdlib, type-safe, auto-escaping)
- `golang.org/x/sync/errgroup` — concurrent goroutine management with error propagation
- `github.com/jackc/pgx/v5` — PostgreSQL driver (faster than database/sql for this use case)
- `github.com/redis/go-redis/v9` — Redis client
- `github.com/robfig/cron/v3` — sanctions list daily sync scheduler

### Rust (Rule Engine)
**Version:** 1.75+ (stable)
**Why Rust for the rule engine specifically:**
The rule engine is pure computation — no I/O, no network, no database. It receives a wallet
profile, runs seven O(n) detection passes, and returns red flags. This is Rust's ideal territory:
deterministic performance, zero garbage collection pauses, compile-time correctness guarantees.
Your systems-level understanding of Rust makes this tractable with AI assistance for syntax.

**Integration pattern:** Compiled to a standalone binary. Go calls it as a subprocess, passing
`WalletProfile` JSON via stdin and reading `[]RedFlag` JSON from stdout. This avoids CGO
complexity while keeping a clean service boundary. The binary is embedded in the Docker image.

**Key Rust crates:**
- `serde` + `serde_json` — JSON serialisation/deserialisation (industry standard)
- `chrono` — datetime handling for time-window calculations
- `std` only beyond that — the rule engine needs no external crates for its logic

### Python (ML Microservice Only)
**Version:** 3.11
**Why Python persists:**
The entire machine learning ecosystem — XGBoost, scikit-learn, pandas, numpy, PyTorch Geometric,
DGL for GNNs, SHAP for explainability — exists in Python at production maturity. It does not exist
at the same level in Go or Rust. Python is the native language of ML tooling and there is no
viable alternative for this specific workload. The microservice is intentionally minimal in scope:
one FastAPI app, one endpoint, one model loaded at startup. It does nothing else.

**The ML service is designed for architectural replacement.** The MVP ships with XGBoost trained on
the Elliptic Bitcoin dataset. When operational data accumulates and budget allows, the entire
internal implementation is replaced with a Heterogeneous Temporal GNN without any changes to
the surrounding Go system. The service contract — `POST /classify`, fixed input/output schemas —
is permanently frozen. The internals are not.

**Key Python packages — MVP (XGBoost):**
- `fastapi` + `uvicorn` — minimal API server
- `xgboost` — the trained model
- `numpy` + `pandas` — feature vector construction
- `scikit-learn` — preprocessing, evaluation metrics

**Key Python packages — Beast (GNN, future):**
- `torch` + `torch-geometric` — heterogeneous graph neural network
- `dgl` — alternative GNN framework (evaluate during Beast phase)
- `shap` — GNN + tabular feature attribution
- `mlflow` — model versioning and experiment tracking
- `celery` — async retraining pipeline
- `neo4j` driver — heterogeneous graph store integration

### HTMX (Frontend Interactivity)
**Version:** 1.9.x (single 14KB `.js` file)
**Why HTMX over React/Vue/Svelte:**
React requires Node.js, webpack, a build step, and `node_modules` — ~400-600MB RAM during
development on top of your existing services. HTMX is a single file that you include with
a `<script>` tag. No build step. No npm. No framework. Dynamic page updates via HTML attributes.
Your HP Pavilion runs Go backend + PostgreSQL + Redis + Python ML service — that's already
significant. Removing the React dev server halves your development environment's resource usage.

**What HTMX does:** It intercepts form submissions and anchor clicks, makes AJAX requests to
your Go backend, and swaps the HTML response into a target DOM element. From the analyst's
perspective, the page updates dynamically without reload. From your perspective, you write
Go templates that return HTML fragments — not JSON that a JavaScript framework then renders.

### Cytoscape.js (Wallet Graph)
**Version:** 3.29.x (single `.js` file)
**Why Cytoscape.js:**
It is the graph visualisation library used in actual blockchain forensics tools. Force-directed
layouts, click event handlers, dynamic node/edge styling based on data properties. Works with
vanilla JavaScript — no React required. Included as a static file alongside HTMX.

### Go html/template (Server-Side Rendering)
**Why not Jinja2:** You're now Go-first. `html/template` is Go's stdlib template package.
It auto-escapes HTML (critical for a security tool rendering wallet addresses and transaction
data), is type-safe at runtime, and requires zero external dependencies.

### PostgreSQL 15 (Primary Database)
Stores: investigation cases, sanctions lists, SAR audit logs, analyst sessions.
Uses: `pgx/v5` driver for Go (native protocol, faster than database/sql for this workload).
Extensions enabled: `pg_trgm` for fuzzy wallet address matching in sanctions screening.

### Redis 7 (Cache Layer)
Stores: Blockchain API responses (TTL 1 hour), rate limit counters.
Purpose: Etherscan free tier allows 5 calls/sec, 100K/day. Redis ensures a previously
investigated address never triggers a second API call within the cache window. Without Redis,
the first analyst to investigate Lazarus Group's wallet today uses up an API call. The second
analyst gets the cached response in <1ms.

### Groq API (LLM Inference — Free)
**Model:** `llama-3.3-70b-versatile`
**Why Groq over Claude/OpenAI for this project:** Completely free, no credit card required,
extremely fast inference (Groq's LPU hardware is faster than GPU-based inference).
The LLM is used only for SAR draft generation — one call per investigation when the analyst
explicitly requests it. The free tier is more than sufficient.

### Cobra + Lipgloss (CLI)
**Why Cobra:** The standard Go CLI framework. Used by kubectl, Hugo, GitHub CLI. Clean subcommand
structure, automatic help generation, flag parsing.
**Why Lipgloss:** The Go equivalent of Python's Rich library. Produces styled terminal output
with colours, borders, and tables. Maintained by Charm (same team as Bubbletea). Used by
serious production CLI tools.

---

## 5. Complete Directory Structure

```
tracerdesk/
│
├── backend/                          ← Go main service
│   ├── cmd/
│   │   └── server/
│   │       └── main.go               ← Entry point, dependency wiring
│   ├── internal/
│   │   ├── api/
│   │   │   ├── handlers/
│   │   │   │   ├── investigate.go    ← Investigation request handler
│   │   │   │   ├── cases.go          ← Case management handlers
│   │   │   │   ├── sar.go            ← SAR generation handler
│   │   │   │   └── health.go         ← Health check endpoint
│   │   │   ├── middleware/
│   │   │   │   ├── logging.go        ← Structured request logging
│   │   │   │   ├── ratelimit.go      ← Per-IP rate limiting via Redis
│   │   │   │   └── timeout.go        ← Request timeout enforcement
│   │   │   └── router.go             ← Chi router configuration
│   │   ├── domain/
│   │   │   ├── models.go             ← Core domain structs (WalletProfile, RedFlag, etc.)
│   │   │   └── errors.go             ← Domain-specific error types
│   │   ├── services/
│   │   │   ├── blockchain/
│   │   │   │   ├── service.go        ← Blockchain service interface + implementation
│   │   │   │   ├── etherscan.go      ← Etherscan API client
│   │   │   │   └── blockchair.go     ← Blockchair API client (BTC)
│   │   │   ├── sanctions/
│   │   │   │   ├── service.go        ← Sanctions screening service
│   │   │   │   └── sync.go           ← Daily sanctions list sync job
│   │   │   ├── ruleengine/
│   │   │   │   └── service.go        ← Subprocess caller for Rust binary
│   │   │   ├── ml/
│   │   │   │   └── service.go        ← HTTP client for Python ML microservice
│   │   │   ├── sar/
│   │   │   │   └── service.go        ← Groq API client + SAR generation logic
│   │   │   └── investigation/
│   │   │       └── orchestrator.go   ← errgroup coordinator for all services
│   │   ├── repository/
│   │   │   ├── cases.go              ← Case CRUD operations
│   │   │   ├── sanctions.go          ← Sanctions data access
│   │   │   └── audit.go              ← SAR audit log operations
│   │   └── config/
│   │       └── config.go             ← Environment variable loading
│   ├── templates/                    ← Go html/template files
│   │   ├── base.html                 ← Base layout, head, nav
│   │   ├── workspace.html            ← Main analyst workspace
│   │   ├── cases.html                ← Case management view
│   │   └── partials/
│   │       ├── results.html          ← Full investigation result (HTMX target)
│   │       ├── graph.html            ← Cytoscape graph partial
│   │       ├── flags.html            ← Red flags list partial
│   │       ├── ml_panel.html         ← ML classification panel partial
│   │       ├── sanctions_alert.html  ← Sanctions hit alert partial
│   │       ├── stats.html            ← Wallet statistics bar partial
│   │       └── sar_draft.html        ← SAR draft display partial
│   ├── static/
│   │   ├── htmx.min.js               ← Downloaded once, never changes
│   │   ├── cytoscape.min.js          ← Downloaded once, never changes
│   │   └── style.css                 ← Minimal functional dark theme
│   ├── Dockerfile
│   ├── go.mod
│   └── go.sum
│
├── rule-engine/                      ← Rust standalone binary
│   ├── src/
│   │   ├── main.rs                   ← stdin/stdout JSON I/O
│   │   ├── models.rs                 ← Rust structs mirroring Go domain models
│   │   ├── detectors/
│   │   │   ├── mod.rs                ← Module declarations
│   │   │   ├── structuring.rs        ← Structuring/smurfing detector
│   │   │   ├── velocity.rs           ← Velocity anomaly detector
│   │   │   ├── mixer.rs              ← Mixer/tumbler exposure detector
│   │   │   ├── peel_chain.rs         ← Peel chain pattern detector
│   │   │   ├── rapid_movement.rs     ← Rapid fund pass-through detector
│   │   │   ├── dormancy.rs           ← Dormancy reactivation detector
│   │   │   └── concentration.rs      ← Counterparty concentration detector
│   │   └── engine.rs                 ← Runs all detectors, collects results
│   ├── Cargo.toml
│   └── Dockerfile                    ← Build stage produces binary, copy to Go image
│
├── ml-service/                       ← Python ML microservice
│   ├── app/
│   │   ├── main.py                   ← FastAPI app, model loading at startup
│   │   ├── features.py               ← Feature extraction from WalletProfile
│   │   └── model.py                  ← XGBoost inference wrapper
│   ├── models/
│   │   └── tracerdesk_xgb_v1.json    ← Trained model (from Kaggle training)
│   ├── notebooks/
│   │   ├── 01_eda.ipynb              ← Elliptic dataset exploration
│   │   ├── 02_training.ipynb         ← XGBoost training + evaluation
│   │   └── 03_feature_bridge.ipynb   ← Feature mapping analysis
│   ├── requirements.txt
│   └── Dockerfile
│
├── cli/                              ← Go CLI tool
│   ├── cmd/
│   │   ├── root.go                   ← Cobra root command
│   │   ├── investigate.go            ← `tracerdesk investigate <address>` command
│   │   ├── cases.go                  ← `tracerdesk cases list` command
│   │   └── version.go                ← `tracerdesk version` command
│   ├── internal/
│   │   ├── client.go                 ← HTTP client to Go backend
│   │   └── display.go                ← Lipgloss rendering functions
│   ├── main.go
│   ├── go.mod
│   └── go.sum
│
├── data/
│   └── sanctions/                    ← Local sanctions cache (populated by sync job)
│       ├── ofac_sdn_latest.xml
│       ├── un_consolidated_latest.xml
│       └── eu_fsl_latest.xml
│
├── migrations/                       ← PostgreSQL schema migrations
│   ├── 001_initial_schema.sql
│   ├── 002_sanctions_tables.sql
│   ├── 003_cases_tables.sql
│   └── 004_audit_tables.sql
│
├── docker-compose.yml                ← Orchestrates all services
├── docker-compose.dev.yml            ← Development overrides (volume mounts, hot reload)
├── .env.example                      ← Template for required environment variables
├── Makefile                          ← Common development commands
└── README.md                         ← Public-facing documentation
```

---

## 6. Data Models & Domain Objects

These are the canonical data structures that flow through the entire system.
Every service either produces or consumes these types. Go structs are the
source of truth; Rust structs and Python dicts mirror them exactly.

### Core Investigation Flow Types

```
Transaction
├── hash: string (0x-prefixed hex, 64 chars for ETH; 64 chars for BTC)
├── from_address: string (normalised to lowercase)
├── to_address: string (normalised to lowercase)
├── value_native: float64 (ETH in wei converted to ETH, BTC in satoshi converted to BTC)
├── value_usd: float64 (converted at time of investigation using current price)
├── timestamp: time.Time
├── block_number: uint64
├── gas_used: uint64 (ETH only, 0 for BTC)
└── is_internal: bool (ETH internal transactions flag)

WalletProfile
├── address: string
├── chain: string (enum: "eth" | "btc")
├── total_transactions: int
├── total_volume_usd: float64
├── unique_counterparties: int
├── first_seen: *time.Time (nullable — wallet may have no transactions)
├── last_seen: *time.Time (nullable)
├── avg_tx_value_usd: float64
├── tx_frequency_per_day: float64
├── transactions: []Transaction (all transactions, sorted newest first)
└── fetch_metadata:
    ├── cached: bool
    ├── cache_age_seconds: int
    └── api_source: string ("etherscan" | "blockchair")

RedFlag
├── flag_type: string (enum — see Rule Engine section)
├── severity: string (enum: "CRITICAL" | "HIGH" | "MEDIUM" | "LOW")
├── explanation: string (human-readable, complete sentence, written for a compliance officer)
├── evidence_hashes: []string (transaction hashes that triggered this flag)
├── triggered_by: string (name of the detector function — for auditability)
└── metadata: map[string]any (detector-specific additional data)

SanctionsHit
├── wallet_address: string
├── entity_name: string
├── list_source: string (enum: "OFAC_SDN" | "UN_CONSOLIDATED" | "EU_FSL")
├── program: string (e.g. "CYBER2", "DPRK", "IRAN")
├── reason: string
├── date_listed: *time.Time
└── match_type: string (enum: "EXACT" | "FUZZY") — exact address match vs near-match

MLResult
├── risk_score: float64 (0.0 = certainly licit, 1.0 = certainly illicit)
├── classification: string (enum: "ILLICIT" | "LICIT" | "UNCERTAIN")
├── confidence_label: string (e.g. "87.3% illicit probability")
├── top_features: map[string]float64 (feature name → importance weight, top 5)
├── model_version: string
└── caveat: string (always populated — explains model limitations)

InvestigationResult
├── id: uuid (generated at investigation time)
├── wallet: WalletProfile
├── red_flags: []RedFlag
├── ml_result: MLResult
├── sanctions_hits: []SanctionsHit
├── graph_data: GraphData (see below)
├── overall_risk: string (enum: "CRITICAL" | "HIGH" | "MEDIUM" | "LOW")
├── overall_risk_rationale: string (one sentence explaining the rating)
├── investigated_at: time.Time
└── investigation_duration_ms: int64

GraphData (Cytoscape-ready format)
├── nodes: []GraphNode
│   ├── id: string (wallet address)
│   ├── label: string (truncated address: first 8 + "...")
│   ├── node_type: string (enum: "TARGET" | "COUNTERPARTY" | "EXCHANGE" | "MIXER")
│   └── risk_level: string (enum: "SANCTIONED" | "HIGH" | "MEDIUM" | "LOW" | "UNKNOWN")
└── edges: []GraphEdge
    ├── source: string (from address)
    ├── target: string (to address)
    ├── volume_usd: float64 (drives edge weight in visualisation)
    ├── tx_count: int (number of transactions on this edge)
    └── hash_sample: string (one representative transaction hash)
```

### Case Management Types

```
Case
├── id: uuid
├── title: string (analyst-provided)
├── wallet_address: string
├── chain: string
├── status: string (enum: "OPEN" | "ESCALATED" | "CLOSED" | "STR_FILED")
├── priority: string (enum: "CRITICAL" | "HIGH" | "MEDIUM" | "LOW")
├── assigned_to: string (analyst identifier)
├── investigation_result: InvestigationResult (JSON stored in PostgreSQL)
├── analyst_notes: []CaseNote
├── created_at: time.Time
└── updated_at: time.Time

CaseNote
├── id: uuid
├── case_id: uuid
├── content: string
├── author: string
└── created_at: time.Time

SARDraft
├── id: uuid
├── case_id: *uuid (optional — SAR may exist without a formal case)
├── wallet_address: string
├── draft_content: string (the LLM-generated narrative)
├── disclaimer: string (always the same mandatory text)
├── input_data: map[string]any (exact data passed to LLM — full transparency)
├── model_used: string
├── generated_at: time.Time
├── reviewed_by: *string (populated when analyst marks as reviewed)
├── reviewed_at: *time.Time
└── audit_id: string (immutable reference for regulatory audit trail)
```

### Overall Risk Calculation Logic

```
OVERALL RISK DETERMINATION (evaluated in this priority order):

1. If ANY sanctions_hits exist → CRITICAL (non-negotiable, override everything)

2. If ANY red_flag.severity == "CRITICAL" → CRITICAL
   (mixer exposure with OFAC-sanctioned address is always critical)

3. If ml_result.risk_score > 0.80 AND any red_flag.severity == "HIGH" → CRITICAL

4. If any red_flag.severity == "HIGH" OR ml_result.risk_score > 0.70 → HIGH

5. If any red_flag.severity == "MEDIUM" OR ml_result.risk_score > 0.40 → MEDIUM

6. Otherwise → LOW

RATIONALE STRING is generated by filling a template with the specific trigger:
"Risk rated CRITICAL: direct interaction with OFAC-sanctioned Tornado Cash 
contracts detected in 3 transactions totalling $45,230."
```

---

## 7. Service Architecture — Deep Dive

### 7.1 Investigation Orchestrator

This is the most important service in the system. It is the coordinator that receives a
wallet address, fans out to all intelligence services concurrently, waits for all results,
and assembles the final `InvestigationResult`.

**Concurrency Model:**

```
Request arrives → Orchestrator starts errgroup

    goroutine 1: Blockchain Service
        → Check Redis cache
        → If miss: call Etherscan/Blockchair API
        → Parse and normalise transactions
        → Write to Redis cache
        → Return WalletProfile

    goroutine 2: Sanctions Service
        → Query PostgreSQL sanctioned_addresses table
        → Exact match on wallet address (normalised lowercase)
        → Fuzzy match for near-miss addresses (pg_trgm)
        → Return []SanctionsHit

    goroutine 3: ML Service
        → Construct feature vector from WalletProfile
        → HTTP POST to Python ML service
        → Parse response
        → Return MLResult

    errgroup.Wait() ← blocks until ALL three goroutines complete or one errors

→ If blockchain goroutine fails: return error to user immediately
  (cannot run rule engine without wallet data)
→ If sanctions goroutine fails: log error, continue with empty sanctions_hits
  (partial result is better than failure)
→ If ML goroutine fails: log error, continue with MLResult{classification: "UNCERTAIN"}
  (partial result is better than failure)

After Wait() completes:
→ Run Rust Rule Engine (subprocess, synchronous — needs WalletProfile from goroutine 1)
→ Build GraphData from WalletProfile + SanctionsHits
→ Calculate overall_risk
→ Assemble InvestigationResult
→ Optionally: save InvestigationResult to PostgreSQL as a case
→ Return InvestigationResult to handler
```

**Why Rule Engine runs after Wait():**
The rule engine needs the complete `WalletProfile` from goroutine 1. It cannot start until
goroutine 1 completes. However, it runs locally (no network I/O) so it is fast — typically
under 10ms for wallets with fewer than 1,000 transactions.

**Timeout Configuration:**
The overall investigation request has a 30-second timeout enforced at the middleware level.
Individual service calls have their own timeouts:
- Etherscan: 15 seconds (may be slow for wallets with thousands of transactions)
- Blockchair: 15 seconds
- Python ML service: 5 seconds (local network, should be fast)
- Sanctions query: 2 seconds (local database)
- Rust rule engine subprocess: 5 seconds

---

### 7.2 Blockchain Service

**Responsibilities:** Fetch complete transaction history for an Ethereum or Bitcoin wallet.
Normalise the data. Calculate derived statistics. Cache the result.

**ETH Flow (Etherscan):**
```
Input: address (string), chain = "eth"

Step 1: Normalise address to lowercase hex with 0x prefix
Step 2: Check Redis: key = "wallet:eth:{normalised_address}"
  → HIT: deserialise cached JSON → return WalletProfile immediately
  → MISS: proceed to API calls

Step 3: Call Etherscan API concurrently for:
  a) Normal transactions (module=account, action=txlist)
  b) Internal transactions (module=account, action=txlistinternal)
  c) ERC-20 token transfers (module=account, action=tokentx)
  d) Current ETH/USD price (module=stats, action=ethprice)

Step 4: Merge and deduplicate all transaction sources by hash
Step 5: Convert wei values to ETH, multiply by current USD price
Step 6: Sort all transactions by timestamp descending
Step 7: Calculate derived stats:
  - total_transactions: count of all merged transactions
  - total_volume_usd: sum of all value_usd (absolute, not net)
  - unique_counterparties: distinct addresses that are NOT the target wallet
  - first_seen: timestamp of oldest transaction
  - last_seen: timestamp of newest transaction
  - avg_tx_value_usd: total_volume_usd / total_transactions
  - tx_frequency_per_day: total_transactions / max(days_active, 1)
Step 8: Construct WalletProfile struct
Step 9: Serialise to JSON → write to Redis with TTL = 3600 seconds
Step 10: Return WalletProfile
```

**BTC Flow (Blockchair):**
```
Input: address (string), chain = "btc"

Step 1: Check Redis: key = "wallet:btc:{address}"
Step 2: Call Blockchair API: /bitcoin/dashboards/address/{address}?transaction_details=true
Step 3: Parse response — Blockchair returns stats AND transaction list in one call
Step 4: For each transaction, determine direction (incoming vs outgoing) from input/output arrays
Step 5: Fetch BTC/USD price from Blockchair stats endpoint
Step 6: Convert satoshi values to BTC, multiply by USD price
Step 7: Same derived stats calculation as ETH flow
Step 8: Cache and return
```

**Rate Limit Protection:**
```
Before every Etherscan API call:
  → Check Redis counter: key = "etherscan:calls:{unix_minute}"
  → If counter >= 4 (leaving 1/5 as buffer): wait 1 second
  → Increment counter with TTL = 60 seconds
  → Proceed with API call

This ensures we never exceed Etherscan's 5 calls/sec limit.
The Redis counter expires automatically after 60 seconds.
```

---

### 7.3 Sanctions Service

**Responsibilities:** Two distinct operations:
1. Screen a wallet address against all three sanctions lists
2. Run daily sync jobs to pull updated sanctions data from government sources

**Screening Flow:**
```
Input: address (string)

Step 1: Normalise address (lowercase, strip whitespace, validate format)
Step 2: Run two PostgreSQL queries in parallel:

  Query A — Exact match:
    SELECT * FROM sanctioned_addresses 
    WHERE LOWER(wallet_address) = LOWER($1)
    → Returns: definitive match or empty

  Query B — Fuzzy match (for typosquatted addresses):
    SELECT * FROM sanctioned_addresses
    WHERE similarity(wallet_address, $1) > 0.85
    ORDER BY similarity(wallet_address, $1) DESC
    LIMIT 5
    → Returns: near-matches with similarity scores

Step 3: Merge results, mark each with match_type (EXACT or FUZZY)
Step 4: Return []SanctionsHit (empty if clean)
```

**Daily Sync Flow (runs via cron at 06:00 UTC):**
```
For each sanctions source:
  Step 1: Download XML file from government URL
    - OFAC SDN: https://www.treasury.gov/ofac/downloads/sdn.xml
    - UN: https://scsanctions.un.org/resources/xml/en/consolidated.xml
    - EU: https://webgate.ec.europa.eu/fsd/fsf/public/files/xmlFullSanctionsList_1_1/content
  
  Step 2: Parse XML to extract entries with crypto wallet addresses
    OFAC parsing logic:
      - Iterate <sdnEntry> elements
      - For each entry, find <id> children where <idType> is in the crypto set:
        {"Digital Currency Address - ETH", "Digital Currency Address - XBT",
         "Digital Currency Address - USDT", "Digital Currency Address - XMR",
         "Digital Currency Address - LTC", "Digital Currency Address - ZEC"}
      - Extract <idNumber> as the wallet address
      - Extract lastName/firstName as entity_name
      - Extract <program> as the sanctions program

  Step 3: Upsert all entries into PostgreSQL:
    INSERT INTO sanctioned_addresses (...) 
    ON CONFLICT (wallet_address, list_source) 
    DO UPDATE SET last_verified = NOW(), entity_name = EXCLUDED.entity_name

  Step 4: Log sync result: source, count of addresses upserted, any errors

IMPORTANT: The sync job NEVER deletes entries — it only adds or updates.
Delisted addresses are marked with delisted_at timestamp but kept for audit history.
```

---

## 8. API Contract Design

All routes served by the Go backend. Routes prefixed `/api/` return HTML fragments
for HTMX consumption. Routes prefixed `/api/json/` return JSON for CLI consumption.
Routes without prefix serve full HTML pages.

### Page Routes (Full HTML)

```
GET /
  → Renders workspace.html (main analyst interface)
  → No authentication for MVP

GET /cases
  → Renders cases.html (case management list)

GET /cases/{case_id}
  → Renders case detail view
```

### HTMX Fragment Routes (Return HTML Partials)

```
POST /api/investigate
  Content-Type: application/x-www-form-urlencoded
  Body: address={wallet_address}&chain={eth|btc}
  
  → Runs full investigation (blockchain + rules + ML + sanctions)
  → Returns: results.html partial rendered with InvestigationResult
  → HTMX target: #results
  → On error: returns error.html partial with human-readable message
  → Timeout: 30 seconds

POST /api/generate-sar
  Content-Type: application/x-www-form-urlencoded
  Body: address={wallet_address}&chain={eth|btc}&case_id={optional_uuid}
  
  → Retrieves investigation from case DB or re-runs investigation
  → Calls Groq API to generate SAR draft
  → Logs to sar_audit_log table
  → Returns: sar_draft.html partial
  → HTMX target: #sar-section

POST /api/cases/save
  Content-Type: application/x-www-form-urlencoded
  Body: investigation_id={uuid}&title={string}&priority={string}
  
  → Saves investigation as a named case in PostgreSQL
  → Returns: inline success/error message (HTMX swap)

POST /api/cases/{case_id}/notes
  Content-Type: application/x-www-form-urlencoded
  Body: content={note_text}
  
  → Adds analyst note to case
  → Returns: updated notes list partial
```

### JSON Routes (For CLI and Future API Consumers)

```
POST /api/json/investigate
  Content-Type: application/json
  Body: {"address": "0x...", "chain": "eth"}
  
  → Same investigation logic as HTMX route
  → Returns: InvestigationResult as JSON
  → Status 200: success
  → Status 400: invalid address format
  → Status 503: upstream API unavailable
  → Status 504: investigation timeout

POST /api/json/generate-sar
  Content-Type: application/json
  Body: {"address": "0x...", "chain": "eth"}
  
  → Returns: SARDraft as JSON

GET /api/json/cases
  → Returns: []Case as JSON (paginated, default 20 per page)

GET /health
  → Returns: {"status": "ok", "version": "0.1.0", 
               "services": {"postgres": "ok", "redis": "ok", "ml_service": "ok"}}
  → Checks all downstream service connectivity
```

### Python ML Service Contract

```
POST http://ml-service:8001/classify
Content-Type: application/json
Body: {
  "address": "0x...",
  "chain": "eth",
  "features": {
    "total_transactions": int,
    "total_volume_usd": float,
    "avg_tx_value_usd": float,
    "tx_frequency_per_day": float,
    "unique_counterparties": int,
    "max_single_tx_usd": float,
    "min_single_tx_usd": float,
    "std_tx_value_usd": float,
    "incoming_tx_count": int,
    "outgoing_tx_count": int,
    "in_out_ratio": float,
    "days_active": int,
    "avg_hours_between_txs": float,
    "has_mixer_interaction": int,  // 0 or 1
    "has_darknet_interaction": int, // 0 or 1
    "counterparty_concentration_ratio": float,
    // ... additional features to 165 total, zeros where not computable
  }
}

Response 200:
{
  "risk_score": 0.94,
  "classification": "ILLICIT",
  "confidence_label": "94.2% illicit probability",
  "top_features": {
    "has_mixer_interaction": 0.342,
    "total_volume_usd": 0.189,
    "counterparty_concentration_ratio": 0.143,
    "tx_frequency_per_day": 0.098,
    "std_tx_value_usd": 0.076
  },
  "model_version": "tracerdesk_xgb_v1",
  "caveat": "Model trained on historical Bitcoin transaction data (Elliptic dataset, 
             pre-2019). Accuracy may be reduced for DeFi-native wallets, 2024+ 
             cross-chain activity, and non-Bitcoin chains."
}
```

### Rust Rule Engine Contract (subprocess)

```
STDIN (Go writes this to the subprocess):
  WalletProfile serialised as single-line JSON
  Pipe closes after write

STDOUT (Rust writes this, Go reads it):
  []RedFlag serialised as JSON array
  Empty array [] if no flags detected

STDERR:
  Human-readable error message if rule engine fails
  Go logs stderr content and returns empty []RedFlag (non-fatal)

EXIT CODE:
  0: success (even if no flags detected)
  1: fatal error (malformed input JSON, etc.)
```

---

## 9. Database Schema Design

### Migration 001 — Initial Schema

```sql
CREATE EXTENSION IF NOT EXISTS "uuid-ossp";
CREATE EXTENSION IF NOT EXISTS "pg_trgm";  -- For fuzzy sanctions matching

-- Enum types
CREATE TYPE chain_type AS ENUM ('eth', 'btc');
CREATE TYPE risk_level AS ENUM ('CRITICAL', 'HIGH', 'MEDIUM', 'LOW');
CREATE TYPE case_status AS ENUM ('OPEN', 'ESCALATED', 'CLOSED', 'STR_FILED');
CREATE TYPE match_type AS ENUM ('EXACT', 'FUZZY');
```

### Migration 002 — Sanctions Tables

```sql
CREATE TABLE sanctioned_addresses (
  id              SERIAL PRIMARY KEY,
  wallet_address  VARCHAR(200) NOT NULL,
  entity_name     TEXT NOT NULL,
  list_source     VARCHAR(50) NOT NULL,  -- OFAC_SDN | UN_CONSOLIDATED | EU_FSL
  program         TEXT,
  reason          TEXT,
  date_listed     DATE,
  delisted_at     TIMESTAMPTZ,           -- NULL = still active
  last_verified   TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  raw_entry       JSONB,                 -- Full raw XML entry for audit
  UNIQUE(wallet_address, list_source)
);

-- Exact match index (primary use case)
CREATE INDEX idx_sanctions_address ON sanctioned_addresses(LOWER(wallet_address));

-- Fuzzy match index (pg_trgm for near-match detection)
CREATE INDEX idx_sanctions_fuzzy ON sanctioned_addresses 
  USING gin(wallet_address gin_trgm_ops);

-- Lookup by source for sync job management
CREATE INDEX idx_sanctions_source ON sanctioned_addresses(list_source);

CREATE TABLE sanctions_sync_log (
  id           SERIAL PRIMARY KEY,
  source       VARCHAR(50) NOT NULL,
  started_at   TIMESTAMPTZ NOT NULL,
  completed_at TIMESTAMPTZ,
  records_synced INT,
  errors_count   INT DEFAULT 0,
  error_detail   TEXT,
  status       VARCHAR(20) NOT NULL  -- 'running' | 'completed' | 'failed'
);
```

### Migration 003 — Cases Tables

```sql
CREATE TABLE cases (
  id                   UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  title                VARCHAR(500) NOT NULL,
  wallet_address       VARCHAR(200) NOT NULL,
  chain                chain_type NOT NULL,
  status               case_status NOT NULL DEFAULT 'OPEN',
  priority             risk_level NOT NULL,
  assigned_to          VARCHAR(200),
  investigation_data   JSONB NOT NULL,  -- Full InvestigationResult stored here
  overall_risk         risk_level NOT NULL,
  created_at           TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  updated_at           TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_cases_address ON cases(wallet_address);
CREATE INDEX idx_cases_status ON cases(status);
CREATE INDEX idx_cases_created ON cases(created_at DESC);

-- Full-text search on case title and wallet address
CREATE INDEX idx_cases_fts ON cases 
  USING gin(to_tsvector('english', title || ' ' || wallet_address));

CREATE TABLE case_notes (
  id         UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  case_id    UUID NOT NULL REFERENCES cases(id) ON DELETE CASCADE,
  content    TEXT NOT NULL,
  author     VARCHAR(200) NOT NULL DEFAULT 'analyst',
  created_at TIMESTAMPTZ NOT NULL DEFAULT NOW()
);

CREATE INDEX idx_notes_case ON case_notes(case_id);
```

### Migration 004 — Audit Tables

```sql
CREATE TABLE sar_audit_log (
  id              UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  audit_id        VARCHAR(100) NOT NULL UNIQUE,  -- Human-readable reference
  case_id         UUID REFERENCES cases(id),      -- Optional case link
  wallet_address  VARCHAR(200) NOT NULL,
  chain           chain_type NOT NULL,
  model_used      VARCHAR(200) NOT NULL,
  input_data      JSONB NOT NULL,   -- Exact data passed to LLM
  output_draft    TEXT NOT NULL,    -- Exact text returned by LLM
  disclaimer      TEXT NOT NULL,    -- The mandatory disclaimer text
  generated_at    TIMESTAMPTZ NOT NULL DEFAULT NOW(),
  reviewed_by     VARCHAR(200),     -- Set when analyst marks reviewed
  reviewed_at     TIMESTAMPTZ,
  filed_as_str    BOOLEAN DEFAULT FALSE,
  filed_at        TIMESTAMPTZ
);

-- Every SAR generation is immutable — no UPDATE allowed except reviewed_by/filed fields
-- This is a regulatory audit trail

CREATE INDEX idx_sar_wallet ON sar_audit_log(wallet_address);
CREATE INDEX idx_sar_generated ON sar_audit_log(generated_at DESC);
```

### Entity Relationship Diagram

```
sanctioned_addresses          cases                    sar_audit_log
─────────────────────         ─────────────────────    ─────────────────────
id (PK)                       id (PK, UUID)            id (PK, UUID)
wallet_address ◄─────────────── wallet_address          audit_id (UNIQUE)
entity_name                   chain                    case_id ──────────► cases.id
list_source                   status                   wallet_address
program                       priority                 model_used
reason                        assigned_to              input_data (JSONB)
date_listed                   investigation_data(JSONB) output_draft
delisted_at                   overall_risk             disclaimer
last_verified                 created_at               generated_at
                              updated_at               reviewed_by
sanctions_sync_log            │                        reviewed_at
─────────────────────         ▼
id (PK)               case_notes
source                ─────────────────────
started_at            id (PK, UUID)
completed_at          case_id ──────────► cases.id
records_synced        content
status                author
                      created_at
```

---

## 10. Inter-Service Communication Flows

### Full Investigation Flow (Annotated)

```mermaid
flowchart TD
    A[Analyst submits form\nPOST /api/investigate] --> B[Go Handler\nvalidate address format]
    B --> C{Address format valid?}
    C -- No --> D[Return error partial\nHTMX swaps into results]
    C -- Yes --> E[Investigation Orchestrator\nstarts errgroup context]

    E --> F1[Goroutine 1\nBlockchain Service]
    E --> F2[Goroutine 2\nSanctions Service]
    E --> F3[Goroutine 3\nML Feature Builder]

    F1 --> G1{Redis cache hit?}
    G1 -- Yes --> H1[Deserialise cached WalletProfile]
    G1 -- No --> I1[Call Etherscan/Blockchair API]
    I1 --> J1[Parse + normalise transactions]
    J1 --> K1[Calculate derived stats]
    K1 --> L1[Write to Redis TTL=3600]
    L1 --> H1

    F2 --> G2[Query PostgreSQL\nexact + fuzzy match]
    G2 --> H2[Return sanctions hits]

    F3 --> G3[Build feature vector\nfrom WalletProfile shape]
    G3 --> I3[HTTP POST to\nPython ML Service :8001]
    I3 --> H3[Return MLResult with\nrisk score + top features]

    H1 & H2 & H3 --> M[errgroup.Wait\nall goroutines complete]

    M --> N[Rust Rule Engine\nsubprocess call]
    N --> O[Write WalletProfile JSON to stdin\nRead RedFlag JSON from stdout]
    O --> P[Return RedFlags]

    P --> Q[Build GraphData\nfor Cytoscape.js]
    Q --> R[Calculate overall risk\npriority cascade logic]
    R --> S[Assemble InvestigationResult]
    S --> T[Render results.html template\nwith InvestigationResult data]
    T --> U[Return HTML fragment\nHTMX swaps into #results]
```

### SAR Generation Flow

```mermaid
flowchart TD
    A[Analyst clicks Generate SAR button\nPOST /api/generate-sar] --> B[Go Handler]
    B --> C{Investigation data\navailable in request context?}
    C -- No --> D[Re-run investigation\nfrom wallet address]
    D --> E[InvestigationResult retrieved]
    C -- Yes --> E

    E --> F[Build structured prompt payload\nExtract only facts, no inference]
    F --> G[Generate audit_id\ntimestamp + wallet + random suffix]
    G --> H[INSERT into sar_audit_log\nstatus pending, input_data recorded]
    H --> I[HTTP POST to Groq API\nllama-3.3-70b-versatile\ntemp=0.05]

    I --> J{Groq API response}
    J -- Error/timeout --> K[UPDATE audit log status=failed\nReturn error partial to analyst]
    J -- Success --> L[Extract draft text from response]

    L --> M[UPDATE sar_audit_log\noutput_draft, status=completed]
    M --> N[Attach mandatory disclaimer\nAttach audit_id]
    N --> O[Render sar_draft.html partial]
    O --> P[Return HTML fragment\nHTMX swaps into #sar-section]
```

### Sanctions Sync Flow (Daily Cron)

```mermaid
flowchart TD
    A[Cron triggers at 06:00 UTC] --> B[For each source:\nOFAC, UN, EU]
    B --> C[INSERT sync log\nstatus=running]
    C --> D[HTTP GET sanctions XML\nfrom government URL]
    D --> E{Download success?}
    E -- No --> F[UPDATE sync log status=failed\nSend alert, use existing data]
    E -- Yes --> G[Parse XML\nextract crypto wallet entries]
    G --> H[For each wallet entry:\nINSERT ON CONFLICT DO UPDATE\nlast_verified = NOW]
    H --> I[UPDATE sync log\nstatus=completed, records_synced=N]
    I --> J[Log sync result]
    J --> K{More sources?}
    K -- Yes --> B
    K -- No --> L[Sync complete]
```

---

## 11. The Rule Engine — Logic Specification

The Rust rule engine implements seven financial crime typology detectors.
Each detector is a pure function: takes `WalletProfile`, returns `Option<RedFlag>`.
The engine runs all detectors and returns all non-None results.

All monetary thresholds are configurable via constants at the top of each detector module.

### Detector 1 — Structuring (Smurfing)

**Financial crime typology:** Deliberately breaking large transactions into smaller amounts
that fall below regulatory reporting thresholds, to avoid triggering mandatory reporting.
Also known as smurfing.

**Detection logic:**
```
Thresholds to check: [$10,000, $3,000, $1,000, $500]

For each threshold T:
  suspicious_window = 0.85 * T to 0.99 * T (the "just below threshold" zone)
  
  Find all transactions where value_usd falls within suspicious_window
  
  Group these transactions by calendar day (UTC)
  
  For any day where count >= 3:
    → RedFlag(STRUCTURING, HIGH)
    → Explanation names the specific threshold and day
    → Evidence contains the transaction hashes for that day
    → Return immediately (first match wins)

Return None if no structuring detected across all thresholds
```

**Severity:** Always HIGH (structuring is intentional evasion by definition)

---

### Detector 2 — Velocity Anomaly

**Financial crime typology:** Sudden dramatic increase in transaction volume or frequency
on a wallet that was previously low-activity. Associated with layering — funds suddenly
moving after being placed or rested in a "buffer" wallet.

**Detection logic:**
```
Requirement: wallet must have >= 10 total transactions to avoid false positives
  (low-activity wallets have inherently high variance)

Calculate baseline:
  historical_window = ALL transactions
  total_days = (last_seen - first_seen).days, minimum 1
  historical_daily_avg_usd = total_volume_usd / total_days

Calculate recent:
  recent_window = last 7 days from last_seen
  recent_txs = transactions where timestamp >= (last_seen - 7 days)
  recent_volume_usd = sum of value_usd for recent_txs
  recent_daily_avg_usd = recent_volume_usd / 7

Detection threshold:
  If recent_daily_avg_usd > historical_daily_avg_usd * 5:
    multiplier = recent_daily_avg_usd / historical_daily_avg_usd
    severity = CRITICAL if multiplier > 20, HIGH if multiplier > 10, MEDIUM otherwise
    → RedFlag(VELOCITY_ANOMALY, computed_severity)

Also check frequency (not just volume):
  historical_freq = total_transactions / total_days
  recent_freq = len(recent_txs) / 7
  If recent_freq > historical_freq * 10 AND len(recent_txs) >= 5:
    → RedFlag(VELOCITY_ANOMALY, MEDIUM) with frequency framing
```

---

### Detector 3 — Mixer/Tumbler Exposure

**Financial crime typology:** Direct interaction with cryptocurrency mixing services,
which pool multiple users' funds and redistribute equivalent amounts to sever the
transaction trail. Most major mixer addresses are OFAC-sanctioned.

**Detection logic:**
```
Maintain two sets of known addresses (updated periodically from OFAC and community sources):

KNOWN_MIXER_ADDRESSES — contracts and service addresses for:
  - Tornado Cash (all contracts, OFAC sanctioned 2022)
  - ChipMixer (seized 2023)
  - Blender.io (OFAC sanctioned 2022)
  - Bitcoin Fog (indicted 2021)
  [Full list maintained in mixer_addresses.txt in the rule engine's data directory]

KNOWN_DARKNET_ADDRESSES — market hot wallets for:
  - Hydra (OFAC sanctioned 2022)
  - RAMP
  [Full list from public OFAC actions and blockchain intelligence community]

For each transaction in wallet.transactions:
  If to_address OR from_address is in KNOWN_MIXER_ADDRESSES:
    → RedFlag(MIXER_EXPOSURE, CRITICAL)
    → Explanation names the specific mixer and OFAC sanction status
    → Calculate total value flowing through mixer interactions

  If to_address OR from_address is in KNOWN_DARKNET_ADDRESSES:
    → RedFlag(DARKNET_EXPOSURE, CRITICAL)
    → Similar structure

Severity is always CRITICAL — any mixer interaction is a severe compliance signal.
Volume of interaction is included in explanation but does not change severity.
```

---

### Detector 4 — Peel Chain

**Financial crime typology:** A layering technique where a wallet sends nearly all of
its balance to a new wallet in a single transaction, keeping only a small "peeled" amount.
This creates a long chain of single-purpose wallets that are difficult to trace manually.

**Detection logic:**
```
Filter to outgoing transactions (where from_address == wallet.address)

For each outgoing transaction tx:
  Approximate wallet balance at time of tx:
    balance_estimate = total funds received up to tx.timestamp
                     - total funds sent before tx.timestamp
  
  If balance_estimate > 0:
    peel_ratio = tx.value_native / balance_estimate
    
    If peel_ratio > 0.85 (sent >85% of available balance):
      Mark tx as a peel candidate

If count(peel_candidates) >= 3:
  → RedFlag(PEEL_CHAIN, HIGH)
  → Explanation describes the pattern: "X sequential transfers each moved >85% 
    of available balance..."
  → Evidence: hashes of peel candidate transactions

NOTE: A single large outbound transaction (e.g. someone selling all their crypto)
looks like a peel but requires context. The threshold of 3+ occurrences significantly
reduces false positives on normal user behaviour.
```

---

### Detector 5 — Rapid Fund Movement

**Financial crime typology:** Funds received by the wallet are retransmitted within
minutes or hours, with no economic purpose for holding them. The wallet is being used
as a "pass-through" — a layering technique that adds a hop without custody.

**Detection logic:**
```
Sort all transactions by timestamp ascending

For each incoming transaction (to_address == wallet.address):
  Look forward in the sorted list for outgoing transactions
  (from_address == wallet.address)
  
  For each subsequent outgoing transaction within 30 minutes:
    Record this as a rapid_pair (incoming_tx, outgoing_tx)
    
    Calculate amount ratio: outgoing.value / incoming.value
    If ratio > 0.8 (sent back >80% of what was received):
      Mark as high-confidence rapid movement

If count(rapid_pairs) >= 3:
  severity = HIGH if avg_ratio > 0.8 else MEDIUM
  → RedFlag(RAPID_MOVEMENT, severity)
  → Explanation: "X instances of funds received and retransmitted within 30 minutes"
```

---

### Detector 6 — Dormancy Reactivation

**Financial crime typology:** A wallet that has been completely inactive for an extended
period (months or years) suddenly reactivates and moves significant value. Associated
with delayed laundering operations where criminals deliberately "rest" funds to allow
investigative attention to diminish before moving them.

**Detection logic:**
```
Sort all transactions by timestamp ascending

For consecutive pairs of transactions (tx_i, tx_i+1):
  gap_days = (tx_i+1.timestamp - tx_i.timestamp).days
  
  If gap_days >= 180:  // 6+ months of inactivity
    This is a dormancy event
    
    post_reactivation_volume = sum of value_usd for all transactions after tx_i+1
    post_reactivation_count = count of transactions after tx_i+1
    
    If post_reactivation_volume > 1000:  // Not just dust collection
      → RedFlag(DORMANCY_REACTIVATION, MEDIUM)
      → Explanation: "Wallet dormant for X days, reactivated on [date] 
        moving $Y across Z transactions"
    
    Return on first dormancy event found
    (multiple dormancy periods would require separate analysis)
```

---

### Detector 7 — Counterparty Concentration

**Financial crime typology:** When a single counterparty accounts for an overwhelming
proportion of all transaction volume, it can indicate: controlled wallet networks
(multiple wallets owned by same actor), shell entity relationships, structured
aggregation from multiple sub-wallets into a single destination.

**Detection logic:**
```
Build counterparty_volume map:
  For each transaction tx:
    If tx.from_address == wallet.address:
      counterparty = tx.to_address
    Else:
      counterparty = tx.from_address
    counterparty_volume[counterparty] += tx.value_usd

Find top_counterparty = counterparty with highest accumulated volume

concentration_ratio = top_counterparty_volume / total_volume_usd

If concentration_ratio > 0.80 AND total_transactions > 5:
  (Requiring >5 transactions avoids flagging new wallets with 1-2 transactions)
  → RedFlag(COUNTERPARTY_CONCENTRATION, MEDIUM)
  → Explanation: "Single counterparty {address[:12]}... accounts for 
    {ratio*100:.0f}% of total transaction volume (${amount:,.0f})"

Note: The counterparty address itself is NOT investigated automatically.
The analyst can click it in the graph to investigate separately.
```

---

## 12. The ML Service — Model & Feature Specification

### Strategic Overview — The Two-Phase ML Architecture

The ML service is built on a modular upgrade path. It ships as a working XGBoost classifier
(the MVP) and evolves into a Heterogeneous Temporal Graph Neural Network (the Beast) as
operational data accumulates and budget allows. These are not two different projects —
they are two versions of the same service behind the same fixed API contract.

The Go backend never knows which version is running. It sends the same JSON. It receives
the same MLResult. The contract is frozen. The internals evolve.

**Why this matters in 2026:**
According to TRM Labs 2026 Crypto Crime Report and Chainalysis 2026 findings, approximately
84% of illicit crypto volume flows through stablecoins, concentrated on TRON/USDT, Solana,
BSC, Polygon, Arbitrum, Base, and cross-chain bridges (640+ active bridges, $21B+ in
cross-chain flows). A model trained exclusively on pre-2019 Bitcoin transaction data
captures a fraction of this landscape. The MVP is honest about this limitation and documents
it explicitly. The Beast removes it systematically. Both are better than the manual alternative.

---

### THE BEAST — Target ML Architecture (Funded Phase)

This is the primary design target. Everything in the MVP is scaffolding toward this.

#### Why a Heterogeneous Graph Neural Network

Financial crime does not live in individual transactions. It lives in the relationships between
transactions — the subgraph patterns that emerge when you trace funds across multiple hops,
multiple chains, and multiple entity types. A wallet that looks clean in isolation may be the
third hop in a peel chain when you look at its neighbourhood.

XGBoost operates on tabular features of a single wallet in isolation. A GNN operates on the
entire subgraph surrounding that wallet — every counterparty, every counterparty's counterparty,
the bridges used, the protocols touched, the timing relationships. This is the difference between
reading one word and reading the paragraph. Financial crime patterns are written in paragraphs.

Heterogeneous means the graph has multiple node types (wallets, transactions, smart contracts,
bridges, exchanges) and multiple edge types (ETH transfer, USDT transfer, bridge crossing,
DEX swap, mixer deposit). Each edge type carries different information about the flow of funds.
A model that treats "wallet sent ETH" and "wallet crossed a bridge to Polygon" as the same
type of relationship is discarding critical investigative signal.

#### Beast Architecture Components

**Data Acquisition — Unified Blockchain Intelligence Service**

A new Go service running in parallel to the existing Blockchain Service. It calls commercial
unified APIs that provide multi-chain coverage with a single normalised interface.

Primary: Covalent GoldRush API
- Single REST endpoint returns complete transaction history, decoded events, bridge detections,
  token transfers, and USD values across 100+ chains including TRON, Solana, all EVMs, BSC
- Coverage includes cross-chain bridge annotations — which bridge was used, source and
  destination chains, amount bridged
- Free tier exists for development; production volume requires paid tier

Secondary: Bitquery GraphQL (Coinpath)
- Deep cross-chain money-flow tracing via graph queries
- Traces funds through bridges, mixers, and multi-hop paths
- Used for deep investigation on flagged wallets, not every investigation

Real-time augmentation: Moralis Streams
- Webhook subscriptions on high-risk wallets, known mixer addresses, sanctioned addresses
- Triggers re-investigation automatically when a monitored wallet receives new transactions
- Bridges the gap between investigation-on-demand and continuous monitoring

All data flows through a normalisation layer that converts chain-specific formats into the
chain-agnostic WalletProfile format. Adding a new chain requires only a configuration update
to the normalisation layer — no core architecture changes.

**Training Data — The Living Super-Dataset**

The Beast's accuracy depends entirely on the quality and recency of its training data.
This is a continuous pipeline, not a one-time training run.

Base seed (available immediately):
- Elliptic2 full corpus: 49M Bitcoin wallet clusters, 196M graph edges, subgraph-level labels
  representing a 1000x expansion over the original Elliptic dataset
- StableAML dataset (arXiv Feb 2026): ETH-stablecoin specific transaction graph with
  labeled mixer interactions, bridge exploits, and DeFi laundering patterns

Augmentation from known illicit sources (automated seeding):
- All OFAC/EU/UN sanctions-listed wallet addresses and their transaction graphs
- Public exploit and seizure lists (Ronin Bridge, Nomad, various DeFi exploits)
- TRM Labs and Chainalysis public threat intelligence reports
- BitcoinAbuse community tracker, TRON abuse tracker

Hierarchical labeling system (auditable and versioned):
- Gold labels: confirmed by sanctions lists, law enforcement disclosures, verified exploits
  These are ground truth. The model treats them with highest confidence.
- Silver labels: flagged CRITICAL or HIGH by the rule engine, confirmed by community abuse lists
  High confidence but not legally confirmed. Weighted lower than gold.
- Weak labels: generated by semi-supervised contrastive pre-training on unlabeled flows
  Pattern-based estimates. Used for pre-training, not fine-tuning.

Active Learning Loop (the most powerful component):
When TracerDesk is deployed and analysts are using it, every case they investigate and
close with a confirmed disposition (suspicious / not suspicious) is a labeled data point.
The model continuously improves from its own operational usage. This is the flywheel:
more analysts → more labeled cases → better model → more accurate alerts → more analysts.

Uncertain predictions (risk score 0.40-0.60) are automatically queued to a Human-in-the-Loop
(HITL) review interface where analysts can review the wallet and label it. These uncertain
cases are the most valuable training data because they are on the model's decision boundary.

**Core Model — Heterogeneous Temporal GAT**

Architecture: Heterogeneous Graph Attention Network (HAN or GATv2) with:
- Chain-specific edge type embeddings (ETH transfer, USDT transfer, bridge cross, DEX swap, mixer deposit)
- Sinusoidal time encodings on edges (captures temporal patterns in transaction sequences)
- Node types: wallet, transaction, smart contract, bridge endpoint, exchange cluster
- Training objective: Focal loss on illicit class (down-weights easy negatives, focuses on hard cases)
  + Subgraph contrastive regularisation (ensures embeddings of similar subgraphs cluster together)

Output: Node-level wallet embeddings capturing the structural position of the wallet in the
transaction graph — where it sits, what surrounds it, what patterns its neighbourhood exhibits.

Final classifier head: Hybrid XGBoost
- Input: GNN wallet embedding concatenated with 120+ local tabular features
  (velocity, concentration, bridge count, stablecoin ratio, DEX interaction count,
   mixer exposure binary, counterparty concentration, cross-chain hop count, etc.)
- Output: risk_score (0.0-1.0), classification, top contributing features and subgraph patterns
- Why hybrid: The GNN captures structural patterns; XGBoost captures statistical anomalies.
  Neither alone is sufficient. Together they cover the full spectrum of detection.

**Inference — Production-Viable Ego-Subgraph Approach**

Full graph inference (running the GNN on the entire blockchain transaction graph) is not
feasible in real-time — the graph has billions of nodes. Instead, TracerDesk uses inductive
ego-subgraph inference:

At investigation time:
1. Retrieve the target wallet and its top-N counterparties (N=50-100, configurable)
2. For each counterparty, retrieve their top-M counterparties (1-2 hop depth)
3. Build a small local subgraph (~200-500 nodes) representing the wallet's immediate neighbourhood
4. Run GNN forward pass on this subgraph only — milliseconds, not seconds
5. Extract the target wallet's embedding from the subgraph
6. Concatenate embedding with local tabular features
7. Run hybrid XGBoost head → MLResult

This subgraph is cached in the heterogeneous graph store (Neo4j or specialised graph DB)
with 24-hour TTL — expensive to build once, cheap to reuse.

Fallback: if graph store is unavailable or subgraph build fails, degrade gracefully to
local tabular features only (same as MVP). Flag this degradation in the MLResult caveat.
The investigation never fails — it degrades to the MVP behaviour instead.

**Explainability — Non-Negotiable**

Every Beast prediction cites:
- Which subgraph pattern drove the GNN embedding (GNNExplainer attribution)
  Example: "TRON-USDT bridge velocity subgraph — three hops from sanctioned mixer"
- Which tabular features drove the XGBoost head (SHAP values)
  Example: "bridge_count: 0.34, stablecoin_ratio: 0.21, counterparty_concentration: 0.18"
- Training scope caveat: which dataset version the model was trained on, cutoff date
- Model version: exact version string for audit trail

This is Principle 1 (Show Your Work) applied to the most complex component.

**MLOps Monitoring Loop**

The Beast requires active maintenance or it decays. Financial criminals adapt faster than
annual retraining cycles.

Weekly:
- Compute illicit precision/recall on internal hold-out set (saved cases + new labeled streams)
- Alert if PR-AUC drops >5% from baseline — this indicates concept drift

Drift detection:
- KS test on key feature distributions (compare last 7 days vs training distribution)
- New typologies (zero-knowledge mixers, account abstraction laundering) are detected by
  rising volumes of UNCERTAIN classifications — the model is encountering unknown patterns

Continuous fine-tuning:
- New HITL labels feed into fine-tuning of the XGBoost hybrid head (hours, not days)
- Quarterly full retrain of the GNN backbone on the accumulated super-dataset (cloud GPUs)

**Realistic Accuracy Path**

Starting point (Elliptic2 only, no operational data): 85-90% illicit precision/recall on time-holdout
After 3 months operational deployment with HITL labeling: 92-94% on VASP-relevant wallets
After 6-12 months: 94-96% on stablecoin/cross-chain flows — the dominant illicit volume category

Global ceiling for any transparent open-source system: ~90-93% due to:
- New zero-knowledge/privacy chains reducing on-chain visibility
- Emergent laundering families requiring new labeled data before detection
- The model is always a triage tool — the ceiling is structural, not a failure

**Beast Additional Infrastructure Requirements**

New Docker Compose services:
- neo4j or memgraph: heterogeneous graph store (community edition free for development)
- mlflow-server: experiment tracking and model versioning
- Training pipeline: offline job, runs on cloud GPU (Kaggle P100 free for development,
  cloud GPU for production quarterly retrains)

New environment variables:
- GRAPH_STORE_URL, COVALENT_API_KEY, BITQUERY_API_KEY, MORALIS_STREAM_SECRET
- MLFLOW_TRACKING_URI, MODEL_VERSION (for selecting which model version to serve)
- HITL_QUEUE_SIZE (max uncertain cases queued before alerts)

New database migration (Migration 005 — ML Model Versioning):
```sql
CREATE TABLE ml_model_versions (
  id             UUID PRIMARY KEY DEFAULT uuid_generate_v4(),
  version_string VARCHAR(100) NOT NULL UNIQUE,
  model_type     VARCHAR(50) NOT NULL,  -- 'xgboost_mvp' | 'hetero_gnn_beast'
  training_dataset VARCHAR(200) NOT NULL,
  training_date  DATE NOT NULL,
  illicit_precision FLOAT NOT NULL,
  illicit_recall    FLOAT NOT NULL,
  pr_auc            FLOAT NOT NULL,
  deployed_at    TIMESTAMPTZ,
  retired_at     TIMESTAMPTZ,
  notes          TEXT
);

-- Every MLResult references the model version that produced it
ALTER TABLE sar_audit_log ADD COLUMN ml_model_version VARCHAR(100);
```

---

### THE MVP — XGBoost Classifier (Free Tier Phase)

This is what you build in the 14-week plan. It is a real, working, explainable ML classifier.
It is not a toy. It has documented limitations but produces genuine triage signal. It is good
enough to demonstrate domain understanding to any interviewer and good enough to provide real
value to a mid-tier VASP analyst. Do not underestimate what this is.

**Critically: the MVP is also the data collection mechanism that makes the Beast worthwhile.**
Without the MVP running in production collecting real analyst decisions and case dispositions,
the Beast has no proprietary labeled data to fine-tune on. You cannot skip to the Beast.
The MVP must come first.

#### Dataset

**Name:** Elliptic Bitcoin Dataset
**Source:** Publicly released by Elliptic in partnership with MIT. Available on Kaggle.
**Citation:** Weber et al. (2019) — Anti-Money Laundering in Bitcoin: Experimenting
with Graph Convolutional Networks for Financial Forensics.

**Files:**
- `elliptic_txs_features.csv` — 203,769 transactions × 167 columns
  - Column 0: transaction ID (txId)
  - Column 1: time step (1-49, representing 2-week intervals from Jan 2009 to Sep 2017)
  - Columns 2-95: local transaction features (computable from the transaction itself)
  - Columns 96-167: aggregated 1-hop neighbourhood features (averages of local features
    from directly connected transactions in the graph)
- `elliptic_txs_classes.csv` — 203,769 rows × 2 columns (txId, class)
  - class "1" = illicit (4,545 transactions, 2.2%)
  - class "2" = licit (42,019 transactions, 20.6%)
  - class "unknown" = unlabelled (157,205 transactions, 77.2%)
- `elliptic_txs_edgelist.csv` — 234,355 directed edges (from_txId, to_txId)

**Class imbalance:** Severe. 2.2% illicit vs 20.6% licit (in labelled set: 9.8% illicit).
This must be handled or the model will predict "licit" for everything and achieve 90% accuracy
while being useless.

#### Training Protocol

**Train/test split strategy:** Time-based, NOT random.
- Training set: time steps 1-34
- Test set: time steps 35-49
- Why: Random split allows data leakage (model sees "future" patterns during training).
  Time-based split simulates real deployment where the model must generalise to new patterns.

**Class imbalance handling:**
- XGBoost `scale_pos_weight` parameter = licit_count / illicit_count in training set
- This tells XGBoost to penalise illicit misclassifications more heavily
- Also use `eval_metric='aucpr'` (Area Under Precision-Recall curve), not accuracy or AUC-ROC

**Why AUCPR not AUC-ROC:**
AUC-ROC is dominated by the majority class (licit). AUCPR focuses on the minority class
(illicit) — it measures how well the model identifies the thing we actually care about.

**Hyperparameters to tune:**
```
n_estimators: 300-600 (use early stopping with patience=30)
max_depth: 4-8 (deeper = more complex patterns, but more overfitting risk)
learning_rate: 0.01-0.1 (lower = more stable, more trees needed)
subsample: 0.7-0.9 (row sampling per tree)
colsample_bytree: 0.7-0.9 (feature sampling per tree)
scale_pos_weight: calculated from class distribution
min_child_weight: 3-10 (minimum samples in leaf node — reduces overfitting on rare class)
```

**Target metrics on test set:**
- Illicit precision > 0.85 (when you flag something, you're usually right)
- Illicit recall > 0.70 (you're catching most actual illicit transactions)
- If recall is too low, reduce min_child_weight or increase scale_pos_weight
- If precision is too low, increase min_child_weight or max_depth

#### Feature Bridge — Mapping Elliptic Features to API Data

The trained model expects 165 features (columns 2-166 of the Elliptic dataset).
These features were computed from a specific Bitcoin transaction graph structure.
When classifying a new real-world wallet, you compute analogous features from
Etherscan/Blockchair API data.

**Feature mapping (computable from API data → Elliptic feature analogues):**

```
Local features (directly computable):
  total_transactions      → f1: number of transactions
  total_volume_native     → f2: total output value
  avg_tx_value            → f3: average transaction value
  tx_frequency_per_day    → derived from f4: time step info
  unique_counterparties   → f5: number of neighbours
  max_single_tx           → f6: maximum output
  min_single_tx           → f7: minimum output
  std_tx_value            → derived variance feature
  incoming_tx_count       → input count
  outgoing_tx_count       → output count
  in_out_ratio            → input/output ratio
  days_active             → activity duration
  avg_hours_between_txs   → inter-transaction timing
  has_mixer_interaction   → binary flag (0/1)
  counterparty_concentration → Herfindahl-Hirschman Index approximation

Neighbourhood features (approximated from 1-hop counterparty data):
  These are averages of the above metrics across all counterparty wallets.
  For MVP: use zeros for neighbourhood features — this is documented as a limitation.
  Future (Beast): implement full 1-2 hop data collection via Covalent GoldRush.

Padded features:
  Remaining features (up to 165) are padded with 0.0
  README documents exactly which features are zero-padded and why
```

#### Feature Extraction Service (Python — MVP)

```
Function: extract_features(wallet_data: dict) → numpy.ndarray shape (165,)

Input: WalletProfile as JSON dict (received from Go via HTTP POST)

Processing:
  1. Extract all computeable local features
  2. Normalise values (same normalisation as training data where applicable)
  3. Compute neighbourhood features where counterparty data available
  4. Pad remaining positions with 0.0
  5. Return as float32 numpy array of shape (165,)

The feature extraction is the most critical part of the ML service.
A bug here causes silent accuracy degradation — the model runs and returns a score,
but the score is based on wrong inputs. Test this extensively.
```

#### Model Inference Service (MVP)

```
On startup:
  Load tracerdesk_xgb_v1.json into memory
  Validate model can accept (1, 165) shaped input
  Log model version and expected feature count
  Mark service as healthy

On POST /classify:
  Extract features from request body → ndarray shape (1, 165)
  model.predict_proba(features) → probability array shape (1, 2)
  risk_score = probability[:, 1][0]  # P(illicit)
  
  classification:
    risk_score >= 0.60 → "ILLICIT"
    risk_score <= 0.40 → "LICIT"
    otherwise → "UNCERTAIN"  # Avoid overconfidence in the middle range
  
  top_features:
    model.feature_importances_ gives global feature importance
    Extract top 5 by importance weight
    Map feature indices back to human-readable names
  
  Return MLResult JSON
```

#### MVP Known Limitations (Documented Honestly)

These live in the README and are not hidden. Being explicit about limitations is a
professional quality signal, not an admission of failure.

- Trained on pre-2019 Bitcoin transaction data — DeFi, TRON, cross-chain bridges not represented
- Neighbourhood features are zero-padded — model operates with reduced contextual signal
- Classification of Ethereum DeFi-native wallets has reduced accuracy vs pure BTC wallets
- Cannot detect novel typologies that post-date the training data
- The Beast architecture directly addresses every one of these limitations

---

### The Swap — How MVP Becomes Beast

This is the architectural promise of Principle 6. When you are ready to upgrade:

```
What changes (inside Python service, invisible to Go):
  ├── Replace feature extraction: tabular only → ego-subgraph + 120+ multi-chain features
  ├── Replace model: xgboost_mvp → hetero_gnn + xgboost_hybrid_head
  ├── Replace explainability: feature_importances → GNNExplainer + SHAP
  └── Add: Neo4j graph store, Covalent API client, HITL queue

What does NOT change (the frozen contract):
  ├── Endpoint: POST /classify (identical URL)
  ├── Input schema: WalletProfile features JSON (identical structure)
  └── Output schema: MLResult JSON (identical fields)

Go backend change required: ZERO
Frontend change required: ZERO
Rule engine change required: ZERO
Sanctions engine change required: ZERO
```

The upgrade is a Python service internal refactor. Everything else is untouched.

---

## 13. The Sanctions Engine — Data & Sync Specification

### Data Sources

**OFAC SDN (Office of Foreign Assets Control — Specially Designated Nationals)**
- URL: `https://www.treasury.gov/ofac/downloads/sdn.xml`
- Advanced (includes crypto-specific): `https://www.treasury.gov/ofac/downloads/sanctions/1.0/sdn_advanced.xml`
- Update frequency: Updated by OFAC when designations change (typically multiple times per week)
- Our sync: Daily at 06:00 UTC
- Crypto wallet ID types to extract: "Digital Currency Address - ETH", "Digital Currency Address - XBT",
  "Digital Currency Address - USDT", "Digital Currency Address - XMR",
  "Digital Currency Address - LTC", "Digital Currency Address - BCH", "Digital Currency Address - ZEC"

**UN Consolidated Sanctions List**
- URL: `https://scsanctions.un.org/resources/xml/en/consolidated.xml`
- Update frequency: When Security Council resolutions change designations
- Our sync: Daily at 06:00 UTC
- Note: UN list has fewer crypto-specific entries than OFAC but covers different programs

**EU Financial Sanctions List (FSL)**
- URL: `https://webgate.ec.europa.eu/fsd/fsf/public/files/xmlFullSanctionsList_1_1/content`
- Update frequency: Multiple times per week
- Our sync: Daily at 06:00 UTC
- Note: EU list is particularly relevant for European VASPs and FCA-regulated entities

**Known Mixer/Darknet Addresses (community-maintained)**
Stored as flat text files in the rule engine's data directory.
Updated manually when major OFAC actions or community intelligence identifies new addresses.
These are used by the rule engine, not the sanctions service. The distinction matters:
- Sanctions hits = regulatory/legal obligation context
- Mixer exposure = AML typology red flag context

### Sync Implementation Requirements

```
Sync job properties:
  - Must be idempotent (running multiple times produces same result)
  - Must never delete historical records (only add or mark as updated)
  - Must log every sync to sanctions_sync_log table
  - Must not block the main service during sync (runs in background goroutine)
  - Must handle partial failures gracefully (one source failing should not stop others)

Error handling:
  - Network failure downloading XML: retry 3 times with exponential backoff (1s, 2s, 4s)
  - Malformed XML: log the error, skip the source, keep existing data
  - PostgreSQL error during upsert: rollback transaction, log error, retry next scheduled run
  - If all three sources fail for 3 consecutive days: this should trigger an alert
    (for MVP: log CRITICAL level message that would be visible in Render logs)

Data integrity:
  - All wallet addresses stored normalised (lowercase, no whitespace, with chain prefix stripped)
  - ETH addresses: 0x-prefixed, lowercase, 42 chars total
  - BTC addresses: as-is, case-preserved (BTC addresses are case-sensitive for bech32)
  - Upsert key: (wallet_address, list_source) — same address on multiple lists = multiple rows
```

---

## 14. The SAR Generator — Prompt & Audit Specification

### Regulatory Context

A Suspicious Activity Report (SAR), called a Suspicious Transaction Report (STR) in India
under PMLA, is a formal regulatory document filed by a VASP with FIU-IND when they detect
suspicious activity. Key regulatory requirements:
- Filed within 7 days of detection (PMLA requirement)
- Must contain: subject information, account activity, description of suspicious activity
- Must be based on facts, not speculation
- Must identify the typology/predicate offence suspected
- Analyst who files it is personally accountable for its accuracy
- MLROs (Money Laundering Reporting Officers) review before filing

TracerDesk's SAR generator produces a DRAFT that meets the structural requirements
of a regulatory submission but is explicitly NOT a regulatory submission. It is a
starting point that an analyst reviews, edits, and signs off on.

### System Prompt Design

The system prompt sent to Groq/Llama3 must enforce:
1. Facts only — no inference, no speculation, no invented details
2. Regulatory language — specific terminology expected in formal SARs
3. Correct structure — five sections in order
4. Placeholder marking — [REQUIRES ANALYST INPUT] for any gaps
5. No disclaimer — the disclaimer is added programmatically, not by the LLM

**Prompt structure:**
```
SYSTEM:
  Role definition: AML compliance assistant for SAR narrative drafting
  Output format: Five-section structured narrative (A through E)
  Absolute constraints: facts only, use [REQUIRES ANALYST INPUT] for gaps,
    regulatory language throughout, 400-600 words total
  Language guidance: "the transaction pattern is consistent with..." not "probably..."
    "activity exhibits characteristics of..." not "appears to be..."
    "risk indicators include..." not "suspicious because..."

USER:
  Structured JSON containing InvestigationResult fields relevant to SAR:
    - wallet_address, chain, investigation_date
    - wallet_statistics (transaction counts, volumes, dates)
    - red_flags (type, severity, explanation for each)
    - ml_assessment (classification, risk score, confidence)
    - sanctions_hits (entity names, programs, list sources)
```

**SAR Structure (Five Sections):**

```
A. SUBJECT DESCRIPTION
   Who/what is the subject wallet.
   Include: address, chain, account activity period, account type if known.
   If KYC data not available (it won't be in MVP): "Subject wallet details are
   limited to on-chain observable information. KYC documentation [REQUIRES ANALYST INPUT]."

B. ACCOUNT/WALLET ACTIVITY SUMMARY
   Quantitative summary of wallet behaviour.
   Include: total transaction count, total volume, date range, counterparty count,
   average transaction value, transaction frequency.
   No red flags yet — just describe what happened.

C. SUSPICIOUS ACTIVITY DESCRIPTION
   The core of the SAR. Describe the specific activity that triggered the report.
   Reference each red flag by name and explain why it is suspicious.
   Include: specific transaction amounts, dates, counterparty addresses where relevant.
   For mixer exposure: name the specific sanctioned entity.
   For structuring: name the threshold being evaded.
   Do NOT use ML risk score as a standalone justification — it is a supporting indicator only.

D. RISK INDICATORS IDENTIFIED
   Formatted list of AML typologies and red flags detected.
   Each indicator should cite the relevant FATF Recommendation or PMLA provision where applicable.
   Example: "Velocity anomaly consistent with layering (FATF Recommendation 20, 
   PMLA Section 3(c))."

E. ACTION RECOMMENDED
   Based on the evidence, what should happen next.
   Standard options: Enhanced Due Diligence, Customer Query, Account Restriction,
   STR Filing with FIU-IND, Law Enforcement Referral.
   The LLM recommends; the human decides.
```

### Audit Log Requirements

Every SAR generation event creates an immutable record in `sar_audit_log`.

```
Immutable fields (set at creation, never updated):
  audit_id: generated as "SAR-{YYYYMMDD}-{wallet_prefix}-{random_6_chars}"
  wallet_address: the investigated wallet
  input_data: EXACT JSON payload sent to Groq API — not a summary, the full payload
  output_draft: EXACT text returned by Groq API — verbatim, before any processing
  disclaimer: the mandatory disclaimer text (version-stamped in case it changes)
  model_used: exact model string including version
  generated_at: UTC timestamp

Mutable fields (updated by analyst workflow):
  reviewed_by: analyst identifier who reviewed the draft
  reviewed_at: when review was completed
  filed_as_str: whether this draft was ultimately filed as an STR
  filed_at: when it was filed

The audit_id is shown to the analyst in the UI and printed on every export.
If a regulator asks "show me the AI tool's output for this SAR" — the audit_id
retrieves the complete record including exact inputs and outputs.
```

### Mandatory Disclaimer (Exact Text)

This text is stored as a constant in the Go codebase, version-stamped:

```
⚠️  AI-GENERATED DRAFT — DISCLAIMER (TracerDesk v0.1.0)

This document was generated by an AI language model (llama-3.3-70b-versatile via Groq API)
using structured blockchain investigation data as input. It is a DRAFT ONLY and does NOT
constitute a Suspicious Transaction Report (STR) or any regulatory filing.

This draft must be:
1. Reviewed in full by a qualified compliance officer or MLRO
2. Verified for factual accuracy against primary data sources
3. Supplemented with KYC/customer information not available to this tool
4. Approved and signed by an authorised individual before filing
5. Filed through official regulatory channels (FIU-IND portal for Indian VASPs)

Reliance on this draft without human review may constitute a regulatory violation.
Audit Reference: {audit_id} — Generated: {timestamp} UTC
```

---

## 15. Frontend Architecture — HTMX Flow Specification

### Fundamental HTMX Pattern

HTMX intercepts events (form submits, button clicks) and makes HTTP requests.
The server returns HTML fragments. HTMX swaps the fragment into a DOM target element.
No JavaScript written by you is required for this core interaction pattern.

Every HTMX interaction has four attributes:
- `hx-post` or `hx-get`: The URL to call
- `hx-target`: The CSS selector of the element to replace
- `hx-swap`: How to replace it (default: `innerHTML`)
- `hx-indicator`: CSS selector of a loading indicator to show during the request

### Page Layout Structure

```
┌─────────────────────────────────────────────────────────────────┐
│  HEADER                                                         │
│  TracerDesk | Open-Source Crypto AML Investigation Workspace    │
│  [nav: Investigate | Cases]                                     │
├─────────────────────────────────────────────────────────────────┤
│  INPUT PANEL                                                    │
│  [wallet address input] [chain selector] [Investigate button]   │
│  [loading indicator — hidden until HTMX request starts]        │
├─────────────────────────────────────────────────────────────────┤
│  #results  ← HTMX swap target for investigation results        │
│                                                                 │
│  Initially: placeholder text "Submit a wallet address..."       │
│  After investigation: full results panel (see below)            │
├─────────────────────────────────────────────────────────────────┤
│  #sar-section  ← HTMX swap target for SAR draft                │
│                                                                 │
│  Initially: empty                                               │
│  After Generate SAR click: SAR draft with disclaimer           │
└─────────────────────────────────────────────────────────────────┘
```

### Results Panel Structure (after investigation)

```
┌─────────────────────────────────────────────────────────────────┐
│  RISK BANNER                                                    │
│  [CRITICAL / HIGH / MEDIUM / LOW]  [wallet address]  [chain]   │
│  [one-sentence risk rationale]                                  │
├─────────────────────────────────────────────────────────────────┤
│  SANCTIONS ALERT (only shown if sanctions_hits is not empty)    │
│  ⛔ SANCTIONS MATCH: [entity name] | [list] | [program]        │
├───────────────────────────┬─────────────────────────────────────┤
│  GRAPH PANEL              │  FLAGS PANEL                        │
│                           │                                     │
│  [Cytoscape.js network]   │  Red Flags Detected (N)            │
│  Height: 500px            │  ┌─────────────────────────────┐   │
│  Dark background          │  │ [CRITICAL] MIXER_EXPOSURE   │   │
│                           │  │ Direct interaction with...  │   │
│  Node colours:            │  └─────────────────────────────┘   │
│  Gold = target wallet     │  ┌─────────────────────────────┐   │
│  Dark Red = sanctioned    │  │ [HIGH] PEEL_CHAIN           │   │
│  Red = high risk          │  │ Sequential high-ratio...    │   │
│  Green = low risk         │  └─────────────────────────────┘   │
│  Grey = unknown           │                                     │
│                           │  ML ASSESSMENT                      │
│  Click node:              │  Risk Score: 94.2% illicit          │
│  → HTMX investigates      │  Classification: ILLICIT            │
│    clicked address        │  Top features: [feature list]       │
│                           │                                     │
│                           │  [Generate SAR Draft button]        │
│                           │  (hx-post to /api/generate-sar)     │
├───────────────────────────┴─────────────────────────────────────┤
│  STATISTICS BAR                                                 │
│  Transactions | Volume | Counterparties | First Seen | Last Seen│
└─────────────────────────────────────────────────────────────────┘
```

### Cytoscape.js Configuration

**Layout algorithm:** `cose` (Compound Spring Embedder) — force-directed layout that
produces readable graphs for transaction networks. Alternatives: `circle` for wallets
with many equal-weight connections, `breadthfirst` for peel chain visualisation.

**Node click handler:**
When analyst clicks a counterparty node, HTMX fires a new investigation request for
that address. The entire `#results` panel updates with the new investigation. The browser
back button does NOT navigate back — this is a limitation of the HTMX approach.
To navigate back: analyst must re-enter the original address.
For MVP this is acceptable. Future: maintain navigation history in URL hash.

**Edge weight:**
Edge stroke width is mapped to `volume_usd` using Cytoscape's `mapData` function.
Low-volume edges are thin (1px). High-volume edges are thick (up to 8px).
This creates an immediate visual impression of where the money actually flows.

**Graph data size limit:**
Render up to 100 counterparty nodes and 100 edges maximum. Wallets with thousands of
transactions will be truncated. The truncation is shown as a notice: "Showing top 100
counterparties by transaction count. [view all] requires case export."
Without this limit, Cytoscape will freeze the browser for wallets with 10,000+ transactions.

### CSS Design Language

**Theme:** Dark, monospaced, functional. Inspired by terminal interfaces and security tools.
Not a corporate product, not a consumer app. Looks like something a serious analyst would use.

**Colour system:**
```
Background:     #0d1117 (GitHub dark — familiar, easy on eyes during long shifts)
Surface:        #161b22 (cards, panels)
Border:         #21262d (separators)
Text primary:   #c9d1d9 (readable white)
Text secondary: #8b949e (labels, metadata)
Accent blue:    #58a6ff (links, headers, active states)

Risk colours:
  CRITICAL:     #f85149 (red) on #3d1a1a (dark red background)
  HIGH:         #f0883e (orange) on #2d1f00 (dark orange background)
  MEDIUM:       #e3b341 (yellow) on #27261a (dark yellow background)
  LOW:          #3fb950 (green) on #0d2119 (dark green background)
  SANCTIONED:   #8B0000 (dark red) with #FF0000 border (maximum severity signal)
```

**Typography:** `Courier New` monospace throughout. Wallet addresses and transaction hashes
should look like technical data, not marketing copy. Monospace ensures alignment in tables.

**No animations except:** HTMX request indicator fade-in/fade-out. Cytoscape layout animation
disabled (`animate: false`) — the graph should appear immediately, not float into position.

---

## 16. CLI Architecture — Specification

### Command Structure (Cobra)

```
tracerdesk
├── investigate <address> [--chain eth|btc] [--save] [--json]
│     Investigate a wallet address
│     --chain: blockchain (default: eth, auto-detected from address format in future)
│     --save: save result as a case in the database
│     --json: output raw JSON instead of styled terminal output
│
├── cases
│   ├── list [--status open|escalated|closed] [--limit 20]
│   │     List saved cases
│   ├── show <case_id>
│   │     Show full case details
│   └── note <case_id> <note_text>
│         Add a note to a case
│
├── sar <address> [--chain eth|btc] [--case-id uuid]
│     Generate a SAR draft for an address
│     Outputs to terminal + saves to audit log
│
├── sanctions check <address>
│     Quick sanctions-only check (no full investigation)
│
├── sync
│     Manually trigger sanctions list sync (normally runs automatically)
│
└── version
      Show version, build date, model version
```

### CLI Display (Lipgloss)

**Lipgloss styling approach:**
Each logical display element (risk banner, red flag card, stats table, SAR draft)
is its own Lipgloss Style definition. Styles are defined once and reused.

**Risk banner:** Full-width bordered panel. Border colour = risk level colour.
Background = dark version of risk level colour. Bold text.

**Red flag cards:** Left-bordered card (3px solid, colour = severity colour).
Flag type in accent blue, severity label in severity colour, explanation in normal text.
Evidence hashes shown in dim monospace below explanation.

**Statistics table:** Three-column layout using Lipgloss's table utilities.
Metric name | Value | Visual indicator (sparkline if applicable)

**SAR draft:** Yellow-bordered warning panel for disclaimer. Blue-bordered panel for content.
Paginated if longer than terminal height.

**Graph:** Not rendered in CLI. Terminal UI cannot replicate force-directed graphs.
Instead: textual summary of the top 10 counterparties by volume, with risk indicators.
Full graph is only available in the web interface.

### CLI ↔ Backend Communication

The CLI is a separate Go module that talks to the Go backend via HTTP.
It is not a standalone tool — it requires the backend to be running.

**Backend URL configuration:**
- Default: `http://localhost:8080` (local development)
- Override via environment variable: `TRACERDESK_API_URL`
- Override via flag: `--api-url https://tracerdesk.onrender.com`

The CLI calls the JSON API endpoints (`/api/json/investigate`, `/api/json/generate-sar`, etc.)
not the HTMX HTML endpoints. The JSON endpoints return the same data, just not rendered.

---

## 17. Infrastructure & Deployment

### Docker Compose Services

```yaml
Architecture overview:

Service: backend (Go)
  Build: ./backend/Dockerfile
  Port: 8080 → 8080
  Depends: db, redis, ml-service
  Environment:
    DATABASE_URL, REDIS_URL, ML_SERVICE_URL (http://ml-service:8001),
    ETHERSCAN_API_KEY, GROQ_API_KEY, RULE_ENGINE_PATH (/app/rule-engine)
  
Service: rule-engine (Rust binary)
  Build: ./rule-engine/Dockerfile (multi-stage: rust:alpine → copy binary)
  Not a long-running service — compiled binary copied into backend Docker image
  The backend Dockerfile copies the rule-engine binary from the rule-engine image
  Pattern: FROM rule-engine-builder AS binary ... COPY --from=binary /rule-engine /app/

Service: ml-service (Python FastAPI)
  Build: ./ml-service/Dockerfile
  Port: 8001 (internal only, not exposed to host)
  Environment: MODEL_PATH=/app/models/tracerdesk_xgb_v1.json
  On startup: loads XGBoost model into memory

Service: db (PostgreSQL 15)
  Image: postgres:15-alpine
  Port: 5432 (internal only in production, exposed in dev)
  Volume: postgres_data:/var/lib/postgresql/data
  Environment: POSTGRES_DB, POSTGRES_USER, POSTGRES_PASSWORD
  
Service: redis (Redis 7)
  Image: redis:7-alpine
  Port: 6379 (internal only)
  Volume: redis_data:/data
  Command: redis-server --save 60 1 (persist to disk every 60s if 1+ writes)
```

### Multi-Stage Docker Build Strategy

**Go backend Dockerfile:**
```
Stage 1: Build (golang:1.22-alpine)
  - Copy go.mod, go.sum
  - Download dependencies
  - Copy source code
  - go build -o server ./cmd/server
  - Result: single static binary

Stage 2: Runtime (alpine:latest or distroless)
  - Copy binary from stage 1
  - Copy templates/ and static/ directories
  - COPY rule-engine binary from Rust build stage
  - Expose port 8080
  - CMD ["/server"]

Final image size target: <50MB (Go binary + static assets)
```

**Rust rule-engine Dockerfile:**
```
Stage 1: Build (rust:1.75-alpine)
  - Copy Cargo.toml, Cargo.lock
  - Build dummy src/main.rs (caches dependencies)
  - Copy actual source
  - cargo build --release
  - Result: single static binary (Rust compiles to native code)

This image is only used as a build artifact — the binary is copied into the Go image.
```

**Python ML service Dockerfile:**
```
Stage 1: Python 3.11-slim
  - Copy requirements.txt
  - pip install (creates layer cache)
  - Copy source + model file
  - CMD uvicorn app.main:app --host 0.0.0.0 --port 8001

Model file (tracerdesk_xgb_v1.json): trained on Kaggle, committed to repository.
XGBoost models serialise to JSON — small file size (typically 1-5MB).
```

### Database Migration Strategy

Migrations run automatically at Go backend startup:
```
On startup:
  Connect to PostgreSQL
  Create migrations table if not exists: schema_migrations(version, applied_at)
  Read all .sql files from /migrations directory, sorted by version number
  For each migration file:
    Check if version already in schema_migrations
    If not: execute the SQL, insert version record
    If yes: skip (already applied)

This ensures migrations are idempotent and run exactly once.
No separate migration tool needed for MVP.
```

### Environment Variables Reference

```
Required (no defaults):
  ETHERSCAN_API_KEY     — from etherscan.io free registration
  GROQ_API_KEY          — from console.groq.com free registration
  DATABASE_URL          — postgresql+pgx://user:pass@host:5432/db
  REDIS_URL             — redis://host:6379
  POSTGRES_PASSWORD     — for docker-compose db service

Optional (with defaults):
  ML_SERVICE_URL        — default: http://ml-service:8001
  RULE_ENGINE_PATH      — default: ./rule-engine (relative to binary)
  SERVER_PORT           — default: 8080
  CACHE_TTL_SECONDS     — default: 3600
  MAX_INVESTIGATION_SECONDS — default: 30
  SANCTIONS_SYNC_HOUR   — default: 6 (06:00 UTC)
  LOG_LEVEL             — default: INFO (options: DEBUG, INFO, WARN, ERROR)
  ENVIRONMENT           — default: development (options: development, production)
```

### Render.com Deployment

**Services to create on Render:**
1. Web Service (Go backend) — free tier
2. Private Service (Python ML service) — free tier, not publicly exposed
3. PostgreSQL — free tier (90-day retention, sufficient for demo)
4. Redis — free tier (Render's managed Redis)

**Deployment trigger:** Push to `main` branch triggers GitHub Actions, which:
1. Runs test suite
2. If tests pass: triggers Render deploy via webhook

**Render free tier limitations to document:**
- Services sleep after 15 minutes of inactivity
- Cold start takes 30-60 seconds
- For portfolio demo: acceptable
- For production use: requires paid tier

---

## 18. Phase-by-Phase 14-Week Build Plan

### Overview

```mermaid
gantt
    title TracerDesk 14-Week Build Timeline
    dateFormat  YYYY-MM-DD
    section Foundation
    Phase 0 Setup           :p0, 2024-01-01, 7d
    Phase 1 Blockchain      :p1, after p0, 14d
    section Intelligence
    Phase 2 Rule Engine     :p2, after p1, 14d
    Phase 3 ML Service      :p3, after p1, 21d
    section Data
    Phase 4 Sanctions       :p4, after p2, 7d
    section AI
    Phase 5 SAR Generator   :p5, after p4, 7d
    section Interface
    Phase 6 Frontend        :p6, after p5, 14d
    Phase 7 CLI             :p7, after p5, 7d
    section Ship
    Phase 8 Deploy          :p8, after p6, 7d
```

---

### Phase 0 — Environment & Project Skeleton
**Duration:** Week 1
**Goal:** Everything running, nothing working yet

**What gets built:**
- Complete directory structure as defined in Section 5
- Docker Compose with PostgreSQL and Redis running
- Go backend boots and serves a placeholder HTML page at localhost:8080
- Rust crate initialised and compiles (hello world level)
- Python ML service boots with FastAPI (no model yet)
- GitHub repository created, initial commit pushed

**Dependency flow:**
```
Docker Desktop installed
  → docker-compose up -d starts PostgreSQL + Redis
  → Go backend can connect to both (verified via /health endpoint)
  → Python ML service starts independently
  → No inter-service communication yet
```

**Key technical decisions to make during this phase:**
- Confirm Go module path (e.g. `github.com/yourusername/tracerdesk`)
- Set up `.env` with all required environment variables (using dummy values initially)
- Download HTMX and Cytoscape.js static files into backend/static/
- Configure Chi router with middleware: Logger, Recoverer, Timeout(30s)
- Set up Go html/template loading from backend/templates/ directory
- Create Makefile with commands: `make dev`, `make test`, `make build`, `make migrate`

**Milestone:** `make dev` starts all services. Browser shows TracerDesk placeholder page.
`GET /health` returns 200 with all services reporting OK.

**What you DON'T build yet:** Any actual investigation logic. Just infrastructure.

---

### Phase 1 — Blockchain Data Layer
**Duration:** Weeks 2-3
**Goal:** Fetch and structure real wallet data with caching

**What gets built:**
- Etherscan API client (ETH transaction history)
- Blockchair API client (BTC transaction history)
- Redis caching layer for API responses
- WalletProfile construction logic
- Rate limit protection for Etherscan

**Dependency flow:**
```
Etherscan free API key
  → Etherscan client calls txlist, txlistinternal, tokentx, ethprice endpoints
  → Raw response parsed into []Transaction
  → WalletProfile computed from transactions
  → Redis: SET wallet:eth:{address} TTL 3600

Blockchair (no key needed)
  → Single endpoint call returns wallet stats + transactions
  → Same WalletProfile structure

Rate limiter:
  → Before each Etherscan call: check Redis counter wallet:etherscan:ratelimit:{minute}
  → If >= 4: sleep(1 second)
  → Increment counter, proceed
```

**Data normalisation requirements:**
- All ETH addresses stored lowercase with 0x prefix
- All wei values converted to ETH (divide by 1e18) immediately on parse
- All ETH values converted to USD (multiply by current price) immediately on parse
- All timestamps converted to UTC time.Time immediately on parse
- Internal transactions merged with normal transactions, deduplicated by hash

**Testing approach:**
Test against the Lazarus Group Ronin Bridge address: `0x098B716B8Aaf21512996dC57EB0615e2383E2f96`
Expected: hundreds of millions of dollars in transaction volume, multiple counterparties.

Test a dormant wallet (create a new ETH wallet, send 0.001 ETH, it should show 1 transaction).

Test Redis caching: investigate same address twice, verify second call doesn't hit Etherscan
(check Redis directly: `redis-cli GET wallet:eth:0x098b...`).

**Milestone:** Paste Lazarus Group address into the workspace form. The page updates (via HTMX)
to show raw wallet statistics: transaction count, total volume, date range. No flags yet. Just data.

---

### Phase 2 — Rust Rule Engine
**Duration:** Weeks 4-5
**Goal:** Seven working typology detectors, compiled and callable from Go

**What gets built:**
- Complete Rust project structure as defined in Section 5
- All 7 detector modules as specified in Section 11
- Main binary that reads WalletProfile JSON from stdin, writes []RedFlag JSON to stdout
- Go service wrapper that calls the binary as subprocess
- Integration tested against known wallets

**Build sequence:**
```
Week 4:
  1. Set up Rust project with serde + serde_json + chrono dependencies
  2. Define all model structs mirroring Go domain models exactly
  3. Implement stdin/stdout I/O in main.rs
  4. Implement structuring detector (simplest — pure threshold arithmetic)
  5. Implement velocity anomaly detector
  6. Test both detectors with hand-crafted transaction data (JSON file as stdin)

Week 5:
  7. Implement mixer exposure detector (requires known address lookup)
  8. Implement peel chain detector (most complex logic)
  9. Implement rapid movement, dormancy reactivation, counterparty concentration
  10. Implement engine.rs to run all detectors and collect results
  11. Integration: Go ruleengine service wrapper calls compiled binary
  12. End-to-end test: Go → Rust → Go with real wallet data
```

**Known mixers data file:**
Create `rule-engine/data/mixer_addresses.txt` — one address per line.
Seed with Tornado Cash contracts from OFAC's public actions:
- `0x722122df12d4e14e13ac3b6895a86e84145b6967`
- `0xdd4c48c0b24039969fc16d1cdf626eab821d3384`
- `0xd90e2f925da726b50c4ed8d0fb90ad053324f31b`
- `0x910cbd523d972eb0a6f4cae4618ad62622b39dbf`
- `0xa160cdab225685da1d56aa342ad8841c3b53f291`
The Rust binary reads this file at startup and stores the set in memory.

**Subprocess integration protocol:**
```
Go ruleengine service:
  1. Serialise WalletProfile to JSON bytes
  2. Create exec.Cmd pointing to rule-engine binary path
  3. Set cmd.Stdin = bytes.NewReader(walletJSON)
  4. cmd.Run() with 5-second timeout context
  5. Read cmd.Stdout → deserialise []RedFlag
  6. If cmd.Stderr has content → log as warning, return empty flags (non-fatal)
  7. If exit code != 0 → log error, return empty flags (non-fatal)
```

**Milestone:** Run the full stack against Lazarus Group address. The results panel shows:
- CRITICAL: MIXER_EXPOSURE (Tornado Cash interaction)
- HIGH: VELOCITY_ANOMALY (sudden massive inflow)
- Each flag has a specific, complete explanation. No vague messages.

---

### Phase 3 — ML Service (Parallel to Phase 2)
**Duration:** Weeks 6-8 (training on Kaggle, service built on laptop)
**Goal:** MVP XGBoost classifier served via Python FastAPI microservice, with the service
contract designed from day one to accommodate the Beast upgrade without touching Go

**Architectural commitment before writing any code:**
The endpoint is `POST /classify`. The input schema is fixed. The output schema is fixed.
These three things are decided now and never change. Write them down. Everything else is
implementation detail that will be replaced when the Beast is ready.

**Kaggle training work (done on Kaggle platform, not laptop):**

Week 6 — EDA and understanding:
  - Download Elliptic dataset to Kaggle notebook
  - Understand the 166 feature structure (local vs neighbourhood features)
  - Analyse class distribution and imbalance severity — feel the 9.8% illicit problem
  - Visualise transaction graph using NetworkX for intuition
  - Read Weber et al. (2019) paper — understand what the features actually represent
  - Understand why time-based split is essential (data leakage prevention)

Week 7 — Model training:
  - Implement time-based train/test split (steps 1-34 train, 35-49 test)
  - Train XGBoost with scale_pos_weight for class imbalance
  - Evaluate with classification_report — focus ONLY on illicit class precision and recall
  - Tune hyperparameters until: illicit precision > 0.85, illicit recall > 0.70
  - Save trained model as tracerdesk_xgb_v1.json
  - Document in model card: training date, dataset version, final metrics, known limitations

Week 8 — Feature bridge and service:
  - Analyse which Elliptic features can be approximated from API data
  - Build feature extraction function — test it obsessively, a bug here is silent and fatal
  - Create FastAPI microservice with /classify endpoint (the frozen contract)
  - Add model version to every response in the caveat field
  - Add model to repository, build Docker image, integrate with docker-compose
  - Write Migration 005 (ml_model_versions table) even though only one model version exists
    This ensures the audit infrastructure is ready for when Beast deploys

**Critical: feature bridge documentation**
Every feature that is zero-padded (because it cannot be computed from API data)
must be documented in the README with explanation. This is not a flaw to hide —
it's an honest characterisation of the system's capabilities and a clear signal
of what the Beast upgrade will fix.

**Critical: service contract test**
Write an integration test that verifies the /classify endpoint contract has not changed.
This test must pass for both the MVP and any future Beast implementation.
It tests: input schema accepted, output schema returned, caveat field populated,
model_version field populated. The test is the contract enforcer.

**Milestone:** Call the ML service HTTP endpoint with Lazarus Group address features.
Receive risk_score > 0.80, classification = "ILLICIT", top 5 features displayed.
The caveat about model limitations is present. The model_version field is populated.
The ml_model_versions table has one row — the MVP entry.

**Beast Upgrade Trigger (Future — Not Part of 14-Week Plan):**
The upgrade initiates when two conditions are both true:
1. TracerDesk has accumulated 500+ analyst-confirmed case dispositions (operational data)
2. Budget exists for Covalent GoldRush API and cloud GPU quarterly retraining
At that point, the Beast implementation replaces the XGBoost internals. The contract test
still passes. Go never knows anything changed.

---

### Phase 4 — Sanctions Engine
**Duration:** Week 9
**Goal:** Self-maintaining sanctions database, integrated into investigation flow

**What gets built:**
- PostgreSQL sanctions tables (migrations 001, 002)
- OFAC SDN XML downloader and parser
- UN Consolidated XML downloader and parser
- EU FSL XML downloader and parser
- Daily cron job using `github.com/robfig/cron/v3`
- Sanctions screening service (exact + fuzzy match)
- Integration with investigation orchestrator

**Sync job implementation sequence:**
```
1. Create cron job that runs at 06:00 UTC daily
2. Implement OFAC XML downloader (HTTP GET with timeout=60s)
3. Implement OFAC XML parser (extract crypto wallet addresses)
4. Implement PostgreSQL upsert logic
5. Implement sync log recording
6. Test OFAC sync — verify addresses appear in database
7. Repeat for UN and EU sources
8. Implement sanctions screening service
9. Run sync on backend startup (ensures DB populated on first run)
```

**pg_trgm fuzzy matching:**
Fuzzy matching catches typosquatted addresses — addresses that are very similar but
not identical to sanctioned addresses. This is relevant for detecting cases where
someone manually retyped a sanctioned address with one character wrong.
Similarity threshold of 0.85 means 85%+ character sequence overlap required.
This is high enough to avoid false positives while catching clear near-misses.

**Milestone:** The backend starts, triggers sanctions sync, and within 60 seconds the
`sanctioned_addresses` table contains thousands of crypto wallet addresses from OFAC.
Investigating the Tornado Cash contract address returns a sanctions hit with full entity info.

---

### Phase 5 — SAR Draft Generator
**Duration:** Week 10
**Goal:** Groq API integration with full audit trail

**What gets built:**
- Groq Go client (using `github.com/groq-go/groq` or raw HTTP with `net/http`)
- SAR generation service following prompt specification from Section 14
- SAR audit log database operations (migration 004)
- /api/generate-sar endpoint (both HTMX and JSON variants)
- sar_draft.html template with watermarked disclaimer

**Implementation sequence:**
```
1. Add sar_audit_log migration
2. Implement Groq client with timeout=30s and retry logic
3. Design and test system prompt (iterate until SAR quality is good)
4. Implement input data extraction from InvestigationResult
5. Implement audit_id generation
6. Implement pre-generation audit log insert
7. Implement Groq API call
8. Implement post-generation audit log update
9. Attach disclaimer constant to every response
10. Render sar_draft.html template
11. HTMX endpoint: POST /api/generate-sar → returns HTML partial
12. JSON endpoint: POST /api/json/generate-sar → returns SARDraft JSON
```

**Prompt testing approach:**
Before integrating with the full system, test the prompt in isolation:
- Write several test InvestigationResult JSON files (Lazarus Group, clean wallet, structuring case)
- Call Groq API directly with each
- Evaluate: Does the output use only facts from input? Is the structure correct?
  Does it use proper regulatory language? Is it 400-600 words?
- Iterate on system prompt until all tests pass

**Milestone:** Click "Generate SAR Draft" on the Lazarus Group investigation.
A formatted SAR narrative appears below the investigation results, starting with
the mandatory disclaimer, containing five clearly labelled sections, referencing
specific transaction data from the investigation. The audit_id is visible.

---

### Phase 6 — Frontend (HTMX + Cytoscape.js + Go Templates)
**Duration:** Weeks 11-12
**Goal:** Complete analyst workspace UI

**What gets built:**
- Complete workspace.html with all panels as specified in Section 15
- All partial templates in templates/partials/
- style.css following the design language from Section 15
- Investigation results handler returning HTML partials
- Cytoscape.js graph rendering with click-to-drill
- Case save functionality
- Cases list page

**Implementation sequence:**

Week 11 — Core workspace:
```
1. Build base.html with header, nav, static file links
2. Build workspace.html with form + #results placeholder
3. Build the investigation handler's template response
   (This is the most complex template — start here)
4. Build partials/results.html — the container template
5. Build partials/flags.html — red flag cards with severity colours
6. Build partials/ml_panel.html — risk score display
7. Build partials/sanctions_alert.html — red alert banner
8. Build partials/stats.html — statistics bar
9. Test: full investigation flow from form submit to rendered results
```

Week 12 — Graph + SAR + Cases:
```
10. Build partials/graph.html with Cytoscape.js initialisation
11. Implement node click → HTMX new investigation (the drill-through feature)
12. Build partials/sar_draft.html with disclaimer watermark
13. Test SAR generation flow end-to-end
14. Build cases.html — list of saved cases
15. Implement case save button on results panel
16. Style polish — verify all risk colours, layout, typography
17. Test with multiple different wallet types (clean, mixer, sanctioned, dormant)
```

**Template rendering approach:**
Go's html/template uses `{{.FieldName}}` for data. Complex logic should be handled
in Go before the template is called — templates should mostly iterate and display,
not compute. The handler computes `overall_risk`, `overall_risk_rationale`, and all
sorting before passing data to the template.

**Milestone:** Complete demo scenario:
1. Paste Lazarus Group address → CRITICAL banner, sanctions alert, mixer flag, peel chain flag
2. See wallet graph with Tornado Cash in dark red
3. Click Tornado Cash node → see Tornado Cash's own investigation (all its transaction history)
4. Navigate back to Lazarus Group address → click Generate SAR
5. SAR draft appears with correct structure and all data points referenced

---

### Phase 7 — CLI Tool
**Duration:** Week 13
**Goal:** Terminal investigation tool using same Go backend

**What gets built:**
- Separate Go module in cli/ directory
- Cobra command structure as defined in Section 16
- HTTP client that calls Go backend JSON endpoints
- Lipgloss display components (risk banner, flag cards, stats table)
- SAR draft terminal display

**Implementation sequence:**
```
1. Initialise go module, add cobra and lipgloss dependencies
2. Implement root command with --api-url flag
3. Implement HTTP client with configurable base URL and 30s timeout
4. Implement investigate command:
   a. Call POST /api/json/investigate
   b. Parse InvestigationResult JSON response
   c. Render risk banner with Lipgloss
   d. Render sanctions alert if present
   e. Render red flags table
   f. Render stats table
   g. Render ML assessment
   h. Prompt: "Generate SAR draft? [y/N]"
   i. If y: call POST /api/json/generate-sar, render result
5. Implement cases list command
6. Implement cases note command
7. Build binary: go build -o tracerdesk ./main.go
8. Test: ./tracerdesk investigate 0x098B716B... --chain eth
```

**Lipgloss component plan:**
Define all styles at package level in internal/display.go.
Components:
- `RenderRiskBanner(risk string, address string) string`
- `RenderSanctionsAlert(hits []SanctionsHit) string`
- `RenderFlagsTable(flags []RedFlag) string`
- `RenderStatsTable(wallet WalletProfile) string`
- `RenderMLPanel(ml MLResult) string`
- `RenderSARDraft(draft SARDraft) string`
- `RenderError(err string) string`

Each function returns a styled string. The command calls these in sequence and prints them.

**Milestone:**
```bash
$ ./tracerdesk investigate 0x098B716B8Aaf21512996dC57EB0615e2383E2f96 --chain eth
```
Terminal shows: CRITICAL risk banner in red, SANCTIONS MATCH in dark red, three red flag
cards, statistics table, ML score. Type 'y' for SAR draft. Draft prints with disclaimer.

---

### Phase 8 — Tests, CI/CD, Documentation, Deployment
**Duration:** Week 14
**Goal:** Production-quality open-source project ready for public presentation

**What gets built:**
- Test suite for Go backend (unit tests for each service + integration tests)
- Test suite for Rust rule engine (unit tests for each detector)
- GitHub Actions CI workflow
- Render.com deployment configuration
- Complete README.md (as specified below)
- Demo video recording (3-5 minutes)

**Go test requirements:**
```
Unit tests (no external dependencies, use mock interfaces):
  - blockchain service: test WalletProfile construction from mock API responses
  - sanctions service: test address normalisation, test hit detection
  - investigation orchestrator: test overall_risk calculation logic
  - SAR service: test input data extraction from InvestigationResult

Integration tests (require running PostgreSQL and Redis):
  - sanctions sync: verify records appear in database after sync
  - cache: verify second investigation returns cached result
  - full investigation: verify all services return without error

Test data: Create fixture files in backend/testdata/ with known wallet scenarios:
  - lazarus_group_eth.json (known illicit — should fire multiple flags)
  - clean_wallet_eth.json (low activity wallet — should fire no flags)
  - structuring_wallet.json (hand-crafted to trigger structuring)
  - dormant_wallet.json (hand-crafted to trigger dormancy reactivation)
```

**Rust test requirements:**
```
Each detector module has unit tests in #[cfg(test)] section:
  - structuring: test with transactions designed to trigger it, test with clean data
  - velocity: test with spike data, test with stable data
  - mixer: test with known Tornado Cash address, test with clean address
  - peel_chain: test with sequential high-ratio transfers, test with normal transfers
  - All detectors: test that clean wallet returns None (no false positives on empty data)
```

**GitHub Actions CI workflow:**
```
Triggers: push to main or develop, pull_request to main

Jobs:
  test-go:
    runs-on: ubuntu-latest
    services: postgres:15, redis:7
    steps: checkout, setup-go, install deps, go test ./...

  test-rust:
    runs-on: ubuntu-latest
    steps: checkout, setup rust, cargo test

  test-python:
    runs-on: ubuntu-latest
    steps: checkout, setup python 3.11, pip install, pytest ml-service/tests/

  build-docker:
    runs-on: ubuntu-latest
    needs: [test-go, test-rust, test-python]
    steps: docker-compose build (verify images build without error)
    
  deploy: (only on push to main)
    needs: build-docker
    steps: trigger Render deploy webhook
```

**README.md Structure:**
```
1. Project header with one-sentence description
2. Live demo link + demo video link
3. The Problem (3-4 sentences with statistics)
4. What TracerDesk Does (6-bullet feature list)
5. Architecture diagram (simplified ASCII version)
6. Quick Start (5 commands from clone to running)
7. Environment Variables (table: name, required, description)
8. Usage Examples (CLI and web interface)
9. API Reference (key endpoints with request/response examples)
10. Limitations and Known Gaps (Section 20 of this document, summarised)
11. Training Your Own Model (link to Kaggle notebook)
12. Roadmap
13. Contributing
14. License (MIT)
```

**Milestone:** 
- `git push origin main` triggers CI
- All tests pass
- Docker images build
- Render deploys automatically
- `tracerdesk.onrender.com` is live
- 3-minute demo video uploaded to YouTube showing full Lazarus Group investigation
- GitHub repository public with comprehensive README

---

## 19. Security Model

### Threat Model for MVP

TracerDesk MVP does not implement authentication. This is a documented, intentional decision
for a portfolio/open-source tool. Document it clearly. Future versions should add auth.

**What this means:**
- Anyone who can reach the web interface can investigate any wallet
- Anyone can generate SAR drafts
- Anyone can save cases
- This is acceptable for a portfolio demo deployed to Render.com
- It is NOT acceptable for production VASP deployment

**Security measures that ARE implemented:**

Input validation:
- ETH address validation: must match regex `^0x[0-9a-fA-F]{40}$`
- BTC address validation: must match known BTC address formats
- All addresses normalised before use (prevents injection via case variation)
- Form inputs sanitised by Go's html/template auto-escaping (XSS protection)

Rate limiting:
- Per-IP rate limit on investigation endpoint: 10 requests/minute
  (protects Etherscan API quota and prevents abuse)
- Implemented via Redis counter, enforced in Chi middleware

Audit trail:
- Every SAR generation is logged immutably (cannot be deleted, only marked reviewed)
- This is a compliance requirement made into a security property

External API keys:
- All API keys in environment variables, never in code or templates
- `.env` in `.gitignore` — never committed
- `.env.example` committed with placeholder values

SQL injection:
- All PostgreSQL queries use parameterised queries (pgx driver enforces this)
- No string concatenation in SQL ever

### Data Sensitivity

The wallets investigated and the resulting SAR drafts may be sensitive compliance information.

For MVP:
- No user data stored beyond what's in the investigation and case tables
- Investigation results stored in cases table only when analyst explicitly saves
- SAR drafts stored in audit log for regulatory compliance purposes
- PostgreSQL access limited to Go backend container only (not publicly exposed)

---

## 20. Known Limitations — Documented Honestly

This section is a first-class citizen of the project. It lives in the README and is
not hidden. Transparency about limitations is a professional quality signal.

### Technical Limitations

**L1: Public API Rate Limits**
Etherscan free tier: 5 calls/sec, 100,000 calls/day. The Redis cache mitigates this
for repeated investigations of the same address. For a VASP processing thousands of
alerts daily, paid Etherscan API ($49/month) or a self-hosted Ethereum node would
be required. This is documented, not solved, in the MVP.

**L2: ML Model Scope (MVP)**
The XGBoost MVP is trained on the Elliptic Bitcoin dataset (pre-2019 data).
Generalisation limitations:
- Ethereum DeFi-native patterns (Uniswap, Aave interactions) are not represented
- Cross-chain bridge usage is not represented
- 2024-2026 typologies (TRON-based USDT laundering, bridge exploits, ZK mixer usage) are not represented
- The neighbourhood features (columns 96-167) are zero-padded for real-world inference
- Approximately 84% of illicit crypto volume in 2025-2026 flows through stablecoins on chains
  the MVP has no training signal for

The model should be treated as a triage signal, not a definitive classification.
The Beast ML architecture (Section 12) directly addresses every one of these limitations.
The MVP service contract is designed from the start to accommodate the Beast swap.

**L3: Public On-Chain Data Only**
TracerDesk has no access to:
- Internal KYC records (name, ID documents, source of funds declarations)
- Proprietary entity clustering (which wallets belong to the same person or exchange)
- Off-chain intelligence (law enforcement databases, private intelligence feeds)
- Historical transaction monitoring context (whether this customer has been flagged before)
SAR drafts generated without this context will always require significant analyst augmentation.

**L4: Graph Visualisation Truncated at 100 Nodes**
Wallets with very high transaction volumes (e.g. exchange hot wallets, mixer contracts)
have thousands of counterparties. Rendering all of them would freeze the browser.
The graph shows the top 100 counterparties by transaction count. This is sufficient
for investigation purposes but excludes some counterparties.

**L5: BTC Support Limitations**
Bitcoin address formats are more varied than Ethereum (legacy P2PKH, P2SH, bech32, bech32m).
The MVP handles common formats but may fail on exotic address types.
The Elliptic dataset is Bitcoin-focused, giving the ML model stronger baseline
performance for BTC addresses than ETH addresses.

**L6: No TRON Support**
Tron/USDT is the dominant chain for illicit stablecoin flows in 2025 according to
TRM Labs research. TracerDesk MVP does not support TRON. This is the highest-priority
item on the roadmap.

### Regulatory Limitations

**L7: SAR Drafts Are Not Regulatory Submissions**
This cannot be stated strongly enough. No SAR generated by TracerDesk should be
filed with any regulatory authority without human review, editing, and sign-off
by a qualified compliance officer or MLRO. Doing so may constitute a regulatory violation.

**L8: Jurisdiction Specificity**
TracerDesk generates SAR drafts that follow a hybrid FCA/FIU-IND structure.
Other jurisdictions (FinCEN in the US, AUSTRAC in Australia, MAS in Singapore)
have different SAR/STR formats and filing requirements. Using this tool in
jurisdictions other than India and the UK requires format adaptation.

**L9: Not a Legal Product**
TracerDesk is an open-source research and portfolio tool. Deploying it in a
production VASP compliance context without legal review in your jurisdiction
may carry regulatory risk. Consult your legal and compliance counsel before
using this tool in a production context.

### Roadmap Items (Addressing These Limitations)

```
Near-term (next 3 months post-MVP launch):
  [ ] TRON chain support — HIGHEST PRIORITY
        USDT on TRON is the dominant chain for illicit stablecoin flows in 2025-2026.
        Tronscan API is free, similar REST structure to Etherscan.
        Without TRON, TracerDesk is blind to the largest illicit volume category.
  [ ] pg_trgm fuzzy matching tuning (reduce false positives in sanctions screening)
  [ ] 1-hop neighbourhood feature computation (partial Beast prerequisite, removes zero-padding)
  [ ] BSC chain support via Blockchair (low marginal cost, same architecture as BTC)

Medium-term (3-6 months, Beast prerequisites):
  [ ] Authenticated multi-analyst workspace (basic JWT auth)
      Required before Beast deployment — need analyst identity for HITL labeling
  [ ] HITL case disposition tracking
      Accumulate analyst-confirmed case outcomes — this is the Beast's training data
  [ ] ml_model_versions table actively populated with performance metrics per version
  [ ] OSINT adverse media search integration (open source news APIs)
  [ ] Travel Rule compliance checking
  [ ] Covalent GoldRush integration for multi-chain data (Beast data pipeline prerequisite)

Beast Phase (when 500+ labeled cases accumulated + budget available):
  [ ] Elliptic2 dataset integration (49M clusters, 196M edges, subgraph labels)
  [ ] StableAML dataset integration (ETH-stablecoin specific patterns)
  [ ] Training Data Factory pipeline (hierarchical gold/silver/weak labeling)
  [ ] Heterogeneous Temporal GNN backbone (PyTorch Geometric or DGL)
  [ ] Neo4j/Memgraph heterogeneous graph store
  [ ] Hybrid GNN + XGBoost classifier head
  [ ] GNNExplainer + SHAP attribution pipeline
  [ ] Active learning HITL review interface
  [ ] MLOps monitoring: weekly PR-AUC tracking, drift detection
  [ ] Swap MVP internals for Beast internals — Go contract unchanged

Long-term:
  [ ] Self-hosted blockchain node support (remove Etherscan dependency entirely)
  [ ] FinCEN/AUSTRAC/MAS SAR format variants
  [ ] Polygon and Arbitrum chain support
  [ ] Solana chain support (requires different data model — non-EVM, non-UTXO)
  [ ] Integration with FINOS OpenAML (StableAML dataset for stablecoin patterns)
```

---

*End of TracerDesk Technical Specification*
*Document version: 2.0 — Incorporates modular two-phase ML architecture: XGBoost MVP + Heterogeneous GNN Beast upgrade path. Go backend + Rust rule engine + Python ML microservice with frozen service contract.*
*Feed this entire document to TRAE IDE as persistent project context before starting any implementation phase.*
