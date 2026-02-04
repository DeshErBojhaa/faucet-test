#!/usr/bin/env bash
set -euo pipefail

ROOT_DIR="$(cd "$(dirname "${BASH_SOURCE[0]}")/.." && pwd)"
LOG_DIR="${LOG_DIR:-"$ROOT_DIR/.tmp/faucet-e2e"}"
IGNITE_LOG="$LOG_DIR/ignite.log"
TX_LOG="$LOG_DIR/tx.log"
NODE="tcp://localhost:26657"

mkdir -p "$LOG_DIR"

log() {
  echo "[faucet-e2e] $*"
}

json_get() {
  local jq_expr="$1"
  jq -r "$jq_expr"
}

cleanup() {
  if [[ -n "${IGNITE_PID:-}" ]] && kill -0 "$IGNITE_PID" >/dev/null 2>&1; then
    log "Stopping chain (pid $IGNITE_PID)..."
    kill "$IGNITE_PID" >/dev/null 2>&1 || true
    wait "$IGNITE_PID" >/dev/null 2>&1 || true
  fi
}

trap cleanup EXIT

log "Starting chain with Ignite..."
ignite chain serve -y --reset-once >"$IGNITE_LOG" 2>&1 &
IGNITE_PID=$!

log "Waiting for RPC to be ready..."
for _ in $(seq 1 60); do
  if curl -sf "http://localhost:26657/status" >/dev/null; then
    break
  fi
  sleep 1
done

if ! curl -sf "http://localhost:26657/status" >/dev/null; then
  log "RPC did not become ready. Recent logs:"
  tail -n 50 "$IGNITE_LOG" || true
  exit 1
fi


CHAIN_ID="testchain"
log "Chain ID: $CHAIN_ID"

log "Waiting for first block..."
for _ in $(seq 1 60); do
  status_body="$(curl -sf "http://localhost:26657/status" || true)"
  if [[ -n "$status_body" ]]; then
    height="$(printf "%s" "$status_body" | json_get '.result.sync_info.latest_block_height // .sync_info.latest_block_height // "0"' 2>/dev/null || true)"
    if [[ -n "$height" ]] && [[ "$height" != "0" ]]; then
      break
    fi
  fi
  sleep 1
done

run_tx() {
  testchaind tx "$@" \
    --chain-id "$CHAIN_ID" \
    --node "$NODE" \
    --keyring-backend test \
    --yes \
    --gas auto \
    --gas-adjustment 1.3 \
    --fees 2000stake \
    --broadcast-mode block \
    --output json
}

expect_success() {
  local label="$1"
  shift
  if run_tx "$@" >"$TX_LOG" 2>&1; then
    log "OK: $label"
  else
    log "FAILED: $label"
    tail -n 50 "$TX_LOG" || true
    exit 1
  fi
}

expect_failure() {
  local label="$1"
  shift
  if run_tx "$@" >"$TX_LOG" 2>&1; then
    log "UNEXPECTED SUCCESS: $label"
    tail -n 50 "$TX_LOG" || true
    exit 1
  else
    log "Expected failure: $label"
  fi
}

log "Ensuring faucet module has funds..."
FAUCET_ADDR=""
for _ in $(seq 1 10); do
  faucet_json="$(testchaind query auth module-account faucet --node "$NODE" -o json 2>/dev/null || true)"
  if [[ -n "$faucet_json" ]]; then
    FAUCET_ADDR="$(printf "%s" "$faucet_json" | json_get '.account.value.address // empty' 2>/dev/null || true)"
    if [[ -n "$FAUCET_ADDR" ]]; then
      break
    fi
  fi
  sleep 1
done
if [[ -z "$FAUCET_ADDR" ]]; then
  log "Failed to resolve faucet module address. Recent logs:"
  tail -n 50 "$IGNITE_LOG" || true
  exit 1
fi
echo "***** FAUCET_ADDR: $FAUCET_ADDR"
expect_success "fund faucet module" bank send alice "$FAUCET_ADDR" 20000000stake --keyring-backend test --chain-id "$CHAIN_ID" --node "$NODE"

log "Creating three accounts..."
for name in faucet1 faucet2 faucet3; do
  if ! testchaind keys show "$name" --keyring-backend test >/dev/null 2>&1; then
    testchaind keys add "$name" --keyring-backend test >/dev/null
  fi
done

log "Funding accounts for fees..."
for name in faucet1 faucet2 faucet3; do
  addr="$(testchaind keys show "$name" -a --keyring-backend test)"
  expect_success "fund $name" bank send alice "$addr" 2000000stake
done

log "Running faucet success cases..."
expect_success "request 600000 (faucet1)" faucet request 600000 --from faucet1
expect_success "request 700000 (faucet1)" faucet request 700000 --from faucet1
expect_success "request 1000000 (faucet2)" faucet request 1000000 --from faucet2

log "Running faucet failure cases..."
expect_failure "below min per request" faucet request 100000 --from faucet1
expect_failure "above max per request" faucet request 2000000 --from faucet2

log "Querying faucet requests for faucet1..."
testchaind query faucet by-address \
  "$(testchaind keys show faucet1 -a --keyring-backend test)" \
  --node "$NODE" \
  -o json | json_get '"[faucet-e2e] faucet1 requests recorded: \(.requests | length), total: \(.total // \"0\")"'

log "Faucet e2e test completed successfully."
