# TracerDesk Strategic Architecture & Synthesis

Based on a deep reading and high-level reasoning of the `competition analysis.txt` document, this artifact serves as the strategic compass for TracerDesk's architecture. It bridges the gap between the grand synthesis insights and the concrete engineering decisions we need to make today.

## 1. The Core Differentiator: Three-Layer Transparent Integration
The market analysis reveals a critical structural gap: commercial entities own **Data**, **Intelligence**, or **Action**, but none transparently integrate all three. TracerDesk’s absolute moat is the **verifiable integration** of these layers in an open-source, India-first context.

> [!IMPORTANT]
> **Design Mandate**: Every architectural decision must prioritize *explainability* (evidence hashes, feature vectors, clear attribution). This is not just a feature; it is future-proofing against imminent regulatory requirements (like the EU's AMLA guidelines and the Bitcoin Fog legal precedent).

## 2. Immediate Architectural Modifications (MVP / Tier 1 Scope)

The 14-week MVP plan remains structurally intact (Go Orchestrator, Rust Rule Engine, Python ML). However, based on the synthesis, we must immediately inject the following low-cost, high-impact changes into our current development roadmap:

### 2.1 Struct & Domain Model Updates
These must be added to our Go structs and Database schemas **now**, even if they aren't fully utilized until later phases:
- **RedFlag Struct**: Add `confidence float64` (0.0-1.0) to standardize output alongside severity.
- **InvestigationResult Struct**: 
  - Add `aml_risk_index int` (0-100 composite score).
  - Add `attribution_source string` (Enum: `SANCTIONS_CONFIRMED`, `ANALYST_CONFIRMED`, `ALGORITHM_ASSESSED`).
  - Add `nonce string` (UUID generated at investigation start) for cryptographic replay protection.
- **Database Migrations**:
  - Add `publishable boolean` to the `cases` table (enables the future "India Crypto Crime Insights" data collection).

### 2.2 Rule Engine & ML Enhancements
- **Detector 8 (Scam Infrastructure)**: Implement a detector specifically for scam infrastructure (20+ counterparties <$500 in 7 days, 90% outflow in 48h).
- **Configurable Thresholds**: Ensure the Rust rule engine accepts `config.yaml` or env vars for all thresholds, allowing VASPs to adjust risk appetites without recompiling.

### 2.3 UX & Presentation Layer
- **Investigation Copilot**: Rename the "SAR Generator" to "Investigation Copilot" for better market positioning.
- **Investigation Brief**: Add a single Groq LLM call (max_tokens=150) post-investigation to generate a 3-sentence plain-English summary.
- **Deterministic-First Rendering**: The HTMX UI must strictly render in this order: Sanctions Hits $\rightarrow$ Rule Engine Red Flags (by severity/confidence) $\rightarrow$ ML Assessment $\rightarrow$ Investigation Brief $\rightarrow$ Graph $\rightarrow$ Stats.

## 3. The Beast Phase (Tier 2 Architecting for the Future)
While we won't build these today, the MVP must be architected so these can be bolted on later without massive refactoring:

> [!TIP]
> **Proximity Risk Propagation (Graph Indexing)**: Investigating isolated wallets is a blind spot. The Go backend must be structured so that a future background service (using Neo4j) can continuously index high-risk addresses and provide N-hop exposure checks.

- **Token Diversity & Stablecoin Ratio**: The Blockchain service should begin capturing ERC-20 token variance and USDT/USDC volume ratios, as these will directly feed the Beast GNN feature vectors.
- **Bridge Interaction Detection**: Keep transaction parsing modular so we can easily add cross-referencing against known bridge contracts.
- **OSINT Entity Lookup**: Leave room in the Copilot architecture to inject external web-search results for named entities found in metadata.

## 4. The Long-Term Vision (Tier 3 Institutionalization)
The exit value of TracerDesk relies on **Technology + Relationships**. The open-source model is the wedge to acquire institutional relationships in the unserved Indian market.

- **Community Intelligence Layer**: Planning for cryptographically signed Case Exports (JSON) allows decentralized intelligence sharing between VASPs and Law Enforcement.
- **Individual Investigator Mode**: A simplified UI mode can onboard victims and journalists, building community goodwill.
- **The India Crypto Crime Insights Report**: The `publishable` flag we add to the DB today is the seed for a definitive annual report that will establish TracerDesk as the regional authority on crypto crime.

---

### Conclusion & Next Steps
The architectural integrity of TracerDesk is sound. We do not need to overhaul our 14-week plan. Instead, we are applying a precise layer of **regulatory foresight, data model expansion, and market positioning** over our existing technical foundation. 

If you are aligned with this architectural synthesis, our immediate next development step is to update the Go domain structs and Postgres migrations with the new Tier 1 fields (`confidence`, `aml_risk_index`, `attribution_source`, `nonce`, and `publishable`).
