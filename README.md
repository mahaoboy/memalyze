# memalyze

[![CI](https://github.com/mahaoboy/memalyze/actions/workflows/ci.yml/badge.svg)](https://github.com/mahaoboy/memalyze/actions/workflows/ci.yml)
[![Latest Release](https://img.shields.io/github/v/release/mahaoboy/memalyze)](https://github.com/mahaoboy/memalyze/releases/latest)
[![Go Version](https://img.shields.io/github/go-mod/go-version/mahaoboy/memalyze)](go.mod)
[![License: AGPL-3.0](https://img.shields.io/badge/License-AGPL--3.0-blue.svg)](LICENSE)
[![MCP Registry](https://img.shields.io/badge/MCP%20Registry-listed-6f42c1)](https://registry.modelcontextprotocol.io/v0/servers?search=memalyze)
[![mahaoboy/memalyze MCP server](https://glama.ai/mcp/servers/mahaoboy/memalyze/badges/score.svg)](https://glama.ai/mcp/servers/mahaoboy/memalyze)

**MCP-native, self-hosted memory for AI agents — with the governance an enterprise will actually ask for.**

One static binary. Local embeddings. No cloud, no graph database, no Python stack.
Redaction happens **before** anything is written; every read is **audited**.

[Website](https://mahaoboy.github.io/memalyze/) · [MCP Registry](https://registry.modelcontextprotocol.io/v0/servers?search=memalyze) · [Glama](https://glama.ai/mcp/servers/mahaoboy/memalyze) · [v0.2.0](https://github.com/mahaoboy/memalyze/releases/tag/v0.2.0)

```bash
./memalyze          # MCP over stdio, for Claude Code / Cline / any harness
```

[**v0.2.0 is out**](https://github.com/mahaoboy/memalyze/releases/tag/v0.2.0) — static
binaries for linux/darwin/windows, checksums, hash-chained audit verification, backup
checkpoints, and local HTML/JSON governance reports.

![memalyze governance demo](docs/assets/demo.png)

## Video

60-second product overview — what memalyze does and how the redaction + audit loop works:

![memalyze product video](docs/assets/demo-video-cover.png)

📺 [Watch the 60s demo video](assets/memalyze-60s-demo.mp4) — click to stream or download the MP4.

---

## The problem

Every agent framework ships its own memory: a vector table here, a JSON file there, a
"notes" folder somewhere else. Three things follow, and all three hurt in production:

1. **You cannot audit it.** "Which customer's data did the agent read last Tuesday?" has no
   answer, so security review stops the project.
2. **You cannot deploy it offline.** Most options either call a cloud API or download model
   weights from HuggingFace at runtime — both fail inside a bank, a hospital, or a factory.
3. **You cannot keep it small.** Twenty-three tools, a graph database, and a Python
   dependency tree later, the "memory feature" is a second product to operate.

memalyze is the middleware that fixes those three, and nothing else.

## What is different

| | Cloud memory APIs | Framework built-ins | Personal note apps | **memalyze** |
|---|---|---|---|---|
| Where data lives | vendor cloud | inside the framework | local Markdown | **your server / your laptop** |
| How to connect | proprietary API | tied to one framework | MCP | **MCP, any harness, stdio or HTTP** |
| Redaction before write | ❌ | ❌ | ❌ | **✅ 8 rule families, configurable, irreversible by default** |
| Read audit | partial | ❌ | ❌ | **✅ append-only\*, per-actor, exportable** |
| Offline | ❌ | partial | ⚠️ model download needed | **✅ local embeddings, no network** |
| Deployment | SaaS | with the framework | 173 Python packages | **✅ one static binary / one compose file** |
| Tool surface | — | — | 23 tools | **4 tools** |

\* Triggers reject both `UPDATE` and `DELETE`; a SHA-256 hash chain makes later edits visible.
This is **not WORM**: use `audit verify` with a checkpoint stored independently from the database
to detect tail truncation. Anyone who can rewrite both can still fabricate a chain
([`SECURITY.md`](SECURITY.md)).

Not another mem0, and not Basic Memory either: those are good at *remembering*. memalyze
assumes remembering is becoming a commodity and competes on **governance, offline
operation, and a deliberately small surface**.

## 30-second demo

No Ollama, no network, no MCP client:

```bash
./examples/demo/demo.sh
# or: go run ./cmd/memalyze demo
```

It writes a memory containing a phone number, an e-mail and a resident ID, then shows:

- what is actually stored (`[REDACTED:phone]`, not `13800138000`);
- that searching for the original number returns **0 hits**;
- that a business-word search still hits, returning the redacted text;
- the audit rows for the two writes and the two reads.

Details and transcripts: [`docs/s15-redaction-audit.md`](docs/s15-redaction-audit.md).

## Quick start

**Ollama is optional.** Without it memalyze still stores and searches memories: adds
succeed with `embedding_failed: true` and search falls back to keyword/FTS with
`degraded: true`. Add Ollama when you want semantic recall.

### 1. Binary + local embedding model

Prebuilt, checksum-verified (Linux/macOS; Windows: take the `.exe` from the release page):

```bash
curl -fsSL https://raw.githubusercontent.com/mahaoboy/memalyze/main/scripts/install.sh | sh
memalyze --version
ollama pull qwen3-embedding:0.6b      # optional: ~640 MB, 1024-dim, strong on Chinese
```

From source (`Go 1.27+`): `make build`, then `./memalyze --version`.

### 2. Wire it into a harness

Claude Code (project scope):

```bash
claude mcp add --scope project memalyze -- "$(pwd)/memalyze"
cp examples/claude-code/CLAUDE.md ./CLAUDE.md   # makes Claude search before answering
```

Cline: copy `examples/cline/cline_mcp_settings.json` and `.clinerules`.

Any MCP client that reads a `mcpServers` block (Cursor, Windsurf, ChatWise, ModelScope
MCP square, ...). Install the binary once with the script above, then point the client at
it — the server speaks MCP over stdio and stores everything in one SQLite file:

```json
{
  "mcpServers": {
    "memalyze": {
      "command": "memalyze",
      "args": [],
      "env": {
        "MEMALYZE_DB": "/absolute/path/to/memalyze.db",
        "MEMALYZE_TENANT": "default"
      }
    }
  }
}
```

Set `MEMALYZE_HTTP_ADDR` (e.g. `:8080`) plus `MEMALYZE_HTTP_TOKEN` to serve the same four
tools over Streamable HTTP instead of stdio.

DeepSeek Harness — one command, no separate binary install (the plugin copies a static
binary to `~/.memalyze/bin` at boot and registers the agent skill):

```bash
dsh plugin --profile web add dsh-plugin-memalyze
# restart DSH; data lives in ~/.memalyze/memalyze.db
```

The plugin is **packaging only**: the same Go binary and the same four MCP tools serve
Claude Code, Cline and HTTP deployments; only the install path and the tool prefix differ.
The agent instructions for every harness are rendered from one
[`docs/agent-contract.md`](docs/agent-contract.md), so "when to search" cannot drift
between them. Details: [`integrations/dsh/`](integrations/dsh/) and
[`docs/s25-dsh-plugin.md`](docs/s25-dsh-plugin.md).

Generic harness: [`examples/custom-harness/`](examples/custom-harness) — one prompt contract
plus pseudocode. All options: [`examples/README.md`](examples/README.md).

### 3. Or one-click in Claude Desktop (MCPB)

Download the bundle for your platform from the
[v0.2.0 release](https://github.com/mahaoboy/memalyze/releases/tag/v0.2.0) and open it.
Claude Desktop shows an install sheet and asks where to keep `memalyze.db`.

| Platform | File |
|---|---|
| macOS Apple Silicon | `memalyze-0.2.0-darwin-arm64.mcpb` |
| macOS Intel | `memalyze-0.2.0-darwin-amd64.mcpb` |
| Windows x64 | `memalyze-0.2.0-windows-amd64.mcpb` |
| Linux x64 | `memalyze-0.2.0-linux-amd64.mcpb` |

The binary inside is the same `v0.2.0` build as above. These bundles are new and have not
been opened on a real macOS/Windows desktop yet — if the install sheet does not appear,
use the plain binary. The server is also listed in the
[MCP Registry](https://registry.modelcontextprotocol.io/v0/servers?search=memalyze).

### 4. Or run it in Docker (memalyze + Ollama + model pull)

```bash
printf 'MEMALYZE_HTTP_TOKEN=%s\n' "$(openssl rand -hex 24)" > .env
docker compose up -d --build
curl -s http://127.0.0.1:8080/healthz     # {"status":"ok","version":"dev"}
```

Point a Streamable-HTTP MCP client at `http://127.0.0.1:8080/mcp` with
`Authorization: Bearer $MEMALYZE_HTTP_TOKEN`. See [`docs/s16-docker.md`](docs/s16-docker.md).

## Tools

Four, on purpose. Every extra tool is a decision the model has to make.

| Tool | What it does | Notable semantics |
|---|---|---|
| `memory_add` | store a memory | duplicates return the existing id; embedding failure keeps the memory (`embedding_failed=true`); returns `redacted` + rule names |
| `memory_search` | retrieve | vector first, keyword backfill, `degraded` + `degrade_reason` when the vector path is unavailable; empty query lists recent |
| `memory_delete` | soft delete | idempotent for already-deleted ids; unknown id returns a tool error |
| `echo` | wiring check | proves the MCP link works; no business logic |

There is **no** `memory_context` tool: `memory_search` already returns text you can paste
into a prompt, and two overlapping tools make model choice worse (D-017).

## Governance

**Redaction (write path).** Rules run in `memory.Service.Add` *before* dedup, FTS and
embedding — so plaintext never reaches the main table, the full-text index or a vector.

| Rule | Example input | Stored as |
|---|---|---|
| `private_key_block` | `-----BEGIN RSA PRIVATE KEY-----…` | `[REDACTED:private_key]` |
| `id_card_cn` | `110101199003071234` | `[REDACTED:id_card]` |
| `bank_card` | `6222021234567890123` | `[REDACTED:bank_card]` |
| `jwt` | `eyJhbGciOi…` | `[REDACTED:jwt]` |
| `api_key_known_prefix` | `sk-…`, `ghp_…`, `AKIA…` | `[REDACTED:api_key]` |
| `credential_assignment` | `api_key=abcdef123456` | `api_key=[REDACTED:credential]` |
| `email` | `a@b.com` | `[REDACTED:email]` |
| `phone_cn` | `+86 13800138000` | `[REDACTED:phone]` |

Modes: `enforce` (default), `dry-run` (count only, for tuning), `off` (debugging).
Custom rule packs are JSON: [`examples/redaction-rules.json`](examples/redaction-rules.json).

**Audit (read path).** Schema-v3 `audit_log` records actor, tenant, scope, action, memory id,
timestamp, result count, `degraded`, and redaction count. `UPDATE` and `DELETE` triggers plus a
SHA-256 hash chain provide tamper evidence. Search text is stored as **SHA-256 + length** unless
you explicitly set `MEMALYZE_AUDIT_QUERY_PLAIN=1`.

```bash
memalyze audit export --from 2026-10-01 --to 2026-10-31 --format csv --out audit.csv
memalyze audit verify --write-checkpoint ./memalyze.audit.json
memalyze audit verify --checkpoint ./memalyze.audit.json
memalyze audit report --tenant acme --format html --out governance.html
```

`verify` without a checkpoint checks internal consistency only. Exact checkpoint comparison also
detects a deleted (or newly advanced) tail; keep the unsigned checkpoint in an independent trust
domain. `backup` writes a matching `<snapshot>.audit.json` sidecar. Static reports contain only
aggregates and verification state—not memory IDs/content, query text/hash/length, or audit detail.

Set `MEMALYZE_AUDIT_STRICT=on` to return an error when audit append fails. Search then returns no
hits on audit failure; add/delete/reembed side effects are **not rolled back**. See
[`docs/audit-verification.md`](docs/audit-verification.md).

**What is not here yet:** per-user authentication (one token per process, `actor` from
env), audit retention/purge, reversible redaction, or an interactive audit UI.

## Retrieval, measured

Numbers from S8 on a 60-memory Chinese corpus, 16 queries, measured not assumed
([`docs/s8-retrieval-report.md`](docs/s8-retrieval-report.md)):

| Approach | recall@3 | MRR |
|---|---|---|
| `qwen3-embedding:0.6b` (default) | **0.94** | **0.92** |
| CJK bigram FTS5 (keyword backfill) | 0.88 | — |
| `nomic-embed-text` | 0.47 | — |

Two counter-intuitive findings that shaped the design: SQLite FTS5's default tokenizer
cannot search Chinese at all (0.19 recall until we stored bigram text), and RRF fusion
scored *worse* than vector-only, so v0.1 does not fuse. See D-012.

Latency (S14, cold start fixed): warmup 37.8 s in background, then search **1.14 s** with
`degraded=false`; after five idle minutes a fresh process answers in 1.52 s. If the vector
path is unavailable, search degrades to keyword in ≤3 s instead of hanging (D-015/D-018).

## Benchmarks

Reproducible with `make bench` (Go micro-benchmarks, no Ollama or network needed). Numbers below
are from a 4-vCPU Intel Xeon @ 2.00 GHz cloud VM, Go 1.27.1 — full table and method in
[`docs/benchmarks.md`](docs/benchmarks.md).

| Hot path | Result |
|---|---|
| Write-time redaction, typical memory with 5 kinds of PII | **~97 µs** / memory |
| Redaction scan, memory with no PII | ~25 µs, **0 allocations** |
| CJK bigram tokenization (FTS5 backfill) | ~7 µs / memory |
| Cosine similarity, 1024-dim | ~1.7 µs, 0 allocations |
| Brute-force top-5 over **1k** memories (1024-dim) | **~3.3 ms** |
| Brute-force top-5 over **10k** memories (1024-dim) | ~173 ms |
| Static binary (`CGO_ENABLED=0`, `-s -w`) | ~16 MB |

The governance layer adds well under 1 ms per write, so search latency is dominated by the
local embedding call. The 10k figure is why the README calls brute-force scan "fine under ~10k
memories": past that point an ANN index is the next step (see Status).

## How it works

```
harness (Claude Code / Cline / your agent)
   │  MCP: stdio or Streamable HTTP
   ▼
internal/mcp     4 tools, argument conversion only
   ▼
internal/memory  redact → dedup → store → embed; search: vector → keyword → degraded
   ├── internal/govern     rule engine (8 families, JSON configurable)
   ├── internal/store      interface; sqlite impl (memories, embeddings, audit_log)
   ├── internal/embed      float32 BLOB codec, cosine; Ollama client
   └── internal/search     CJK bigram tokenizer + FTS5 MATCH builder
```

- SQLite (WAL) with ULID ids, partial unique index for dedup, soft delete, TTL.
- Vectors are `float32` little-endian BLOBs; search is brute-force cosine (fine under ~10k
  memories, and the honest limit of a single-binary design).
- Schema migrations are versioned via `PRAGMA user_version` (v2 → v3 backfills the audit hash
  chain and installs both append-only triggers).

## Operations

```bash
memalyze audit export --from 2026-10-01 --format csv --out audit.csv   # who read what
memalyze backup --out /var/backups/memalyze-$(date +%F).db             # snapshot + .audit.json checkpoint
memalyze audit verify --checkpoint /var/backups/memalyze-$(date +%F).db.audit.json --db /var/backups/memalyze-$(date +%F).db
memalyze health --url http://127.0.0.1:8080/healthz                    # probe
```

- **systemd**: [`deploy/systemd/memalyze.service`](deploy/systemd/memalyze.service) +
  [`docs/s16-systemd.md`](docs/s16-systemd.md) (hardened unit, env file, backup timer).
- **Docker**: [`docs/s16-docker.md`](docs/s16-docker.md).
- `backup` uses `VACUUM INTO`, so snapshots are consistent under WAL and include the audit
  table; it refuses to overwrite an existing file. It verifies the completed snapshot and writes
  a separate mode-`0600` `.audit.json` checkpoint for restore-time verification.

## Configuration

All through environment variables; defaults work out of the box.

| Variable | Default | Meaning |
|---|---|---|
| `MEMALYZE_DB` | `./memalyze.db` | SQLite path |
| `MEMALYZE_TENANT` | `default` | default tenant for tool calls |
| `MEMALYZE_OLLAMA_URL` | `http://127.0.0.1:11434` | local embedding endpoint |
| `MEMALYZE_EMBED_MODEL` | `qwen3-embedding:0.6b` | embedding model |
| `MEMALYZE_QUERY_TIMEOUT` | `3s` | vector-path budget before degrading |
| `MEMALYZE_KEEP_ALIVE` | `30m` | Ollama model residency |
| `MEMALYZE_REDACT_MODE` | `enforce` | `enforce` / `dry-run` / `off` |
| `MEMALYZE_REDACT_RULES` | *(built-in)* | path to a JSON rule pack |
| `MEMALYZE_AUDIT` | `on` | append audit rows |
| `MEMALYZE_ACTOR` | `local` | actor recorded in audit |
| `MEMALYZE_AUDIT_QUERY_PLAIN` | `off` | store query text (default: hash only) |
| `MEMALYZE_AUDIT_STRICT` | `off` | fail the response when audit append fails; not a mutation rollback |
| `MEMALYZE_HTTP_ADDR` | *(empty = stdio)* | e.g. `:8080` for Streamable HTTP |
| `MEMALYZE_HTTP_TOKEN` | *(empty)* | Bearer token; **required** when binding off-loopback |

## Status

Honest snapshot — this is an early-stage project, not a 1.0.

| Area | State |
|---|---|
| Core memory loop (redact → dedup → store → embed → search with degradation) | ✅ shipped |
| Governance: 8 redaction rule families, hash-chained audit, `audit verify`, backups, reports | ✅ shipped (v0.2.0) |
| Distribution: static binaries ×5 platforms, checksums, `.mcpb` bundles, Docker, systemd, MCP Registry, DSH plugin | ✅ shipped (v0.2.0) |
| Quality: unit + integration tests, CI on every push, reproducible micro-benchmarks | ✅ |
| Per-user authentication and audit retention/purge | ⬜ next |
| ANN index for >10k memories | ⬜ planned |

Known gaps: no per-user auth, no audit retention, the Docker image is not yet built in
CI, brute-force vector scan, Chinese-first defaults (English works, but the tokenizer is
tuned for CJK).

## Docs

| Doc | What it covers |
|---|---|
| [`docs/audit-verification.md`](docs/audit-verification.md) | hash format, checkpoints, strict mode, backup/restore, report privacy |
| [`docs/release-notes-v0.2.0.md`](docs/release-notes-v0.2.0.md) | v0.2.0 features, upgrade, limits, verification |
| [`docs/s15-redaction-audit.md`](docs/s15-redaction-audit.md) | rules, modes, audit schema, demo transcript |
| [`docs/s16-docker.md`](docs/s16-docker.md) | compose stack, token policy, verification status |
| [`docs/s16-systemd.md`](docs/s16-systemd.md) | hardened systemd unit, env file, backup/restore |
| [`docs/s8-retrieval-report.md`](docs/s8-retrieval-report.md) | the 11 retrieval approaches and why this one won |
| [`docs/benchmarks.md`](docs/benchmarks.md) | reproducible micro-benchmarks: redaction, tokenizer, vector scan, binary size |
| [`docs/s13-context-injection.md`](docs/s13-context-injection.md) | the prompt contract that makes models search |
| [`docs/s14-end-to-end.md`](docs/s14-end-to-end.md) | real harness, two sessions, cold-start numbers |
| [`docs/s21-distribution.md`](docs/s21-distribution.md) | release artifacts, channels, post-release checklist |
| [`docs/s25-dsh-plugin.md`](docs/s25-dsh-plugin.md) | DSH plugin design, verification results, known gaps |
| [`docs/agent-contract.md`](docs/agent-contract.md) | one agent contract rendered into CLAUDE.md, .clinerules, DSH and ClawHub skills |
| [`SECURITY.md`](SECURITY.md) | threat model: what is defended, what is out of scope |

## Pilot

Two-week pilot: we install memalyze in your environment, tune the redaction rules to your
data, review the audit export with you, and write down the threat-model gaps we find. No fee;
you keep the deployment and the notes.

[Request a pilot](https://github.com/mahaoboy/memalyze/issues/new?template=pilot.yml&title=%5Bpilot%5D%20) ·
[Integration notes](https://mahaoboy.github.io/memalyze/integration.html)

## Non-goals

- Not a SaaS: you self-host, we do not hold your data.
- Not an agent framework: it never takes over the harness.
- Not a knowledge graph: no entity extraction pipeline, no graph database.
- Not feature-maximal: four tools, one binary, and a hard "no" to anything that needs an
  operator.

## License

AGPL-3.0-or-later (`LICENSE`). Commercial licensing for embedding in closed products:
open an issue titled `commercial license`.

Contributions: see [`CONTRIBUTING.md`](CONTRIBUTING.md). Security reports: see
[`SECURITY.md`](SECURITY.md).
