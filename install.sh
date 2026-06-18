#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")" && pwd)"
INSTALL_DIR="${INSTALL_DIR:-${HOME}/.local/bin}"

"${ROOT_DIR}/build.sh"

mkdir -p "${INSTALL_DIR}"
cp "${ROOT_DIR}/bin/flowc" "${INSTALL_DIR}/flowc"
chmod 0755 "${INSTALL_DIR}/flowc"

echo "installed ${INSTALL_DIR}/flowc"
