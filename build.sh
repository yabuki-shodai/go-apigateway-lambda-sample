#!/bin/bash

set -euo pipefail

ROOT_DIR="$(cd "$(dirname "$0")" && pwd)"
OUTPUT_DIR="$ROOT_DIR/terraform/artifacts"
mkdir -p "$OUTPUT_DIR"

for APP_DIR in "$ROOT_DIR"/api/*; do
  if [ ! -d "$APP_DIR" ]; then
    continue
  fi

  if [ ! -f "$APP_DIR/main.go" ]; then
    continue
  fi

  FUNCTION_NAME="$(basename "$APP_DIR")"
  OUTPUT_ZIP="$OUTPUT_DIR/${FUNCTION_NAME}.zip"

  GOOS=linux GOARCH=amd64 go build -o "$APP_DIR/bootstrap" "./api/${FUNCTION_NAME}"
  rm -f "$OUTPUT_ZIP"
  (
    cd "$APP_DIR"
    zip -q "$OUTPUT_ZIP" bootstrap
    rm -f bootstrap
  )
done
