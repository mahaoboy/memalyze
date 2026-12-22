# Benchmarks

Micro-benchmarks for memalyze's in-process hot paths. They need no Ollama, no network and no
database, so anyone can reproduce them:

```bash
make bench
# equivalent to:
go test -run '^$' -bench . -benchmem ./internal/govern ./internal/search ./internal/embed
```

End-to-end latency including the embedding model (cold start, warm search, degradation) is
measured separately in [`s14-end-to-end.md`](s14-end-to-end.md); retrieval quality
(recall@3 / MRR) is in [`s8-retrieval-report.md`](s8-retrieval-report.md).

## Environment

| | |
|---|---|
| CPU | Intel Xeon @ 2.00 GHz, 4 vCPU (cloud VM) |
| OS / arch | linux / amd64 |
| Go | 1.27.1 |
| Date | 2026-12-22 |

## Results

### Write-time redaction (`internal/govern`)

Inputs: a ~300-byte Chinese memory containing a phone number, e-mail, resident ID, bank card and
an API key; the same-sized memory with no PII; and a ~4 KB document with PII at the end.

| Benchmark | ns/op | MB/s | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `RedactSensitive` (5 PII kinds) | 96,990 | 2.50 | 4,324 | 42 |
| `RedactClean` (no PII) | 25,161 | 6.04 | 0 | 0 |
| `RedactLarge4KB` | 581,545 | 3.55 | 34,399 | 38 |

Takeaway: governance costs ~0.1 ms per typical write and allocates nothing when there is nothing
to redact. It is not the bottleneck — the embedding call is.

### CJK tokenizer for FTS5 backfill (`internal/search`)

| Benchmark | ns/op | MB/s | B/op | allocs/op |
|---|---:|---:|---:|---:|
| `BigramText` | 6,918 | 18.65 | 1,888 | 39 |
| `MatchExpr` | 2,076 | — | 560 | 18 |

### Vectors and brute-force search (`internal/embed`)

Random 1024-dim `float32` vectors (same dimension as the default `qwen3-embedding:0.6b`).

| Benchmark | ns/op | B/op | allocs/op |
|---|---:|---:|---:|
| `Cosine1024` | 1,679 | 0 | 0 |
| `Cosine768` | 1,285 | 0 | 0 |
| `EncodeDecode1024` (BLOB codec round-trip) | 7,168 | 8,192 | 2 |
| `TopK/n=1000` (top-5) | 3,275,374 (≈3.3 ms) | 16,480 | 3 |
| `TopK/n=10000` (top-5) | 172,960,624 (≈173 ms) | 163,936 | 3 |

Takeaway: brute-force scan is effectively free at personal/team scale (1k memories ≈ 3 ms) and
still sub-second at 10k, which is the documented design limit. Beyond that an ANN index is the
planned next step.

### Binary

| Build | Size |
|---|---:|
| `make build` (`CGO_ENABLED=0 -trimpath -ldflags "-s -w"`, linux/amd64) | ~16 MB |

## Caveats

- Shared cloud VMs are noisy; expect ±10–20 % run-to-run. Use `-count 10` with `benchstat` for
  comparisons between commits.
- `TopK` uses synthetic random vectors; real embeddings have the same cost profile because the
  scan is dimension- and count-bound, not content-bound.
