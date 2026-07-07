# gffmap

A high-performance CLI tool for cross-annotation gene ID mapping via spatial overlap. Given two GFF3 files from different annotation sources on the same genome assembly, it finds corresponding gene pairs using genomic coordinate overlap with a heuristic scoring metric.

## Install

```bash
go install github.com/EndCredits/gff3-mapping/cmd/gffmap@latest
```

Requires Go 1.23+.

## Quick start

```bash
gffmap \
  -q peanutbase.gff3 \
  -t ncbi.gff3 \
  -c chr_map.csv \
  --output mapping.tsv
```

## Chromosome map

A two-column CSV (no header) mapping target chromosome IDs to query chromosome IDs:

```csv
NC_092036.1,Arahy.01
NC_092037.1,Arahy.02
```

All target `SeqID` values are normalized to the query naming system before spatial queries.

## Output

All files derive from `--output` (default: `result.tsv`):

| File | Content |
|------|---------|
| `{output}` | Best one-to-one mappings (score >= threshold) |
| `{output}_ambiguous.tsv` | Genes with multiple above-threshold candidates |
| `{output}_unmapped.log` | Genes below threshold or with no candidates |

**Mapping format** (`{output}`):

| Query_ID | Target_ID | Overlap_Score |
|----------|-----------|---------------|
| Arahy.01g000100 | 112045611 | 0.9985 |

**Ambiguous format** (`{output}_ambiguous.tsv`):

| Query_ID | Target_Candidates | Max_Score | Best_Match |
|----------|-------------------|-----------|------------|
| Arahy.01g000300 | 112045613(0.87);112045614(0.81) | 0.87 | 112045613 |

## How it works

1. Both GFF3 files are parsed and filtered to `gene`-type records only.
2. Target gene coordinates are indexed with a spatial interval tree.
3. For each query gene, overlapping target candidates are collected via interval query.
4. Candidates are filtered by strand consistency (same-strand only).
5. A score is computed: `S = overlap_length / min(query_length, target_length)`.
6. The highest-scoring candidate above `--min-score` (default 0.7) is reported as the match.
7. Ambiguous cases (multiple above-threshold candidates) are flagged for BLAST follow-up.

## Flags

| Flag | Default | Description |
|------|---------|-------------|
| `-q`, `--query` | *(required)* | Query annotation GFF3 file |
| `-t`, `--target` | *(required)* | Target annotation GFF3 file |
| `-c`, `--chrom-map` | *(required)* | Chromosome name mapping CSV |
| `-m`, `--min-score` | `0.7` | Minimum overlap ratio threshold (0.0–1.0) |
| `--output` | `result.tsv` | Base name for output files |
| `--target-id-attr` | `Name` | Target GFF3 attribute for gene ID |

## Build from source

```bash
git clone https://github.com/EndCredits/gff3-mapping.git
cd gff3-mapping
go build ./cmd/gffmap/
```

## License

MIT
