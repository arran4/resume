#!/bin/bash
set -euo pipefail

if [[ -z "${SOURCE_DATE_EPOCH:-}" ]]; then
  if ! git rev-parse --is-inside-work-tree >/dev/null 2>&1; then
    echo "Error: SOURCE_DATE_EPOCH is not set and cannot derive deterministic date (not inside a git work tree)." >&2
    exit 1
  fi
  SOURCE_DATE_EPOCH=$(git log -1 --format=%ct -- resume.typ)
fi
if [[ ! "$SOURCE_DATE_EPOCH" =~ ^[0-9]+$ ]]; then
  echo "Error: SOURCE_DATE_EPOCH must be a non-negative integer; supply it explicitly if Git history is unavailable." >&2
  exit 1
fi
export SOURCE_DATE_EPOCH

OUTPUT_PREFIX="${1:-resume}"
OUTPUT_DIR=$(dirname -- "$OUTPUT_PREFIX")
mkdir -p -- "$OUTPUT_DIR/assets"

TYPST_FONT_PATHS=./fonts typst compile resume.typ "${OUTPUT_PREFIX}.pdf"
TYPST_FONT_PATHS=./fonts typst compile --ppi 300 --pages 1 resume.typ "$OUTPUT_DIR/assets/resume-preview.png"
TYPST_FONT_PATHS=./fonts typst compile -f png resume.typ "${OUTPUT_PREFIX}-page-{n}.png"
