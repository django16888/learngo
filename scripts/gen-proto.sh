#!/usr/bin/env bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
PROTOC_BIN="${ROOT_DIR}/tools/protoc/bin/protoc"
PLUGIN_BIN_DIR="${ROOT_DIR}/tools/bin"

if [[ ! -x "${PROTOC_BIN}" ]]; then
  echo "protoc not found at ${PROTOC_BIN}"
  exit 1
fi

if [[ ! -x "${PLUGIN_BIN_DIR}/protoc-gen-go" ]] || [[ ! -x "${PLUGIN_BIN_DIR}/protoc-gen-go-grpc" ]]; then
  echo "protoc plugins not found in ${PLUGIN_BIN_DIR}"
  exit 1
fi

export PATH="${PLUGIN_BIN_DIR}:${PATH}"

"${PROTOC_BIN}" \
  -I "${ROOT_DIR}/api/proto" \
  --go_out="${ROOT_DIR}/api/chatpb" \
  --go_opt=paths=source_relative \
  --go-grpc_out="${ROOT_DIR}/api/chatpb" \
  --go-grpc_opt=paths=source_relative \
  "chat.proto"
