#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
OUTPUT_DIR="${ROOT_DIR}/bin"
OUTPUT_PATH="${OUTPUT_DIR}/storyc"

mkdir -p "${OUTPUT_DIR}"

cd "${ROOT_DIR}/src"
go build -o "${OUTPUT_PATH}" .

echo "built ${OUTPUT_PATH}"
