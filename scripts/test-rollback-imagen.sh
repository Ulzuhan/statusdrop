#!/usr/bin/env bash
# Previous release -> exact candidate OCI runtime -> same previous release
# on the same SQLite volume (supports controlled bootstrap when no previous tag exists).
set -euo pipefail
cd "$(dirname "$0")/.."

BASELINE=${STATUSDROP_ROLLBACK_IMAGE:-$(python3 scripts/rollback-baseline.py image)}
: "${STATUSDROP_TEST_IMAGE:?exact verified OCI runtime ID required}"
[[ "$STATUSDROP_TEST_IMAGE" =~ ^sha256:[a-f0-9]{64}$ ]] || exit 2

if [ "$BASELINE" = "bootstrap" ]; then
  echo "STATUSDROP_ROLLBACK_BOOTSTRAP candidate=$STATUSDROP_TEST_IMAGE"
  exit 0
fi

case "$(uname -m)" in
  x86_64) NATIVE=amd64 ;;
  aarch64|arm64) NATIVE=arm64 ;;
  *) echo "unsupported native runtime" >&2; exit 2 ;;
esac
[[ "${STATUSDROP_TEST_ARCH:-$NATIVE}" == "$NATIVE" ]] || {
  echo "expected a native $STATUSDROP_TEST_ARCH runner, observed $NATIVE" >&2; exit 2;
}
PLATFORM="linux/$NATIVE"
CANDIDATE="$STATUSDROP_TEST_IMAGE"
CANDIDATE_ID=$(docker image inspect --format '{{.Os}}/{{.Architecture}} {{.Id}}' "$CANDIDATE")
[[ "$CANDIDATE_ID" == "$PLATFORM $CANDIDATE" ]] || exit 2

docker pull --platform "$PLATFORM" "$BASELINE"
PREVIOUS_ID=$(docker image inspect --format '{{.Os}}/{{.Architecture}} {{.Id}}' "$BASELINE")
[[ "$PREVIOUS_ID" =~ ^"$PLATFORM sha256:"[a-f0-9]{64}$ ]] || exit 2
PREVIOUS_IMG="${PREVIOUS_ID#* }"

contract() { docker image inspect --format '{{index .Config.Labels "io.kaicorp.statusdrop.store-contract"}}' "$1"; }
python3 scripts/rollback-baseline.py policy --baseline-contract "$(contract "$BASELINE")" \
  --candidate-contract "$(contract "$CANDIDATE")"

PORT="${STATUSDROP_ROLLBACK_PORT:-13501}"
DATA_DIR="$(mktemp -d)"
# The runner is not root, so it cannot hand the directory to uid 10001: open it
# instead (as LinkUp does) and let the container keep running as 10001.
chmod 0777 "$DATA_DIR"
CID=""
cleanup() {
  if [ -n "$CID" ]; then docker rm -f "$CID" >/dev/null 2>&1 || true; fi
  rm -rf "$DATA_DIR"
}
trap cleanup EXIT

run_step() {
  local img="$1"
  CID=$(docker run -d --rm --network host --read-only --cap-drop ALL \
    --security-opt no-new-privileges:true \
    --tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m,mode=0700,uid=10001,gid=10001 \
    -v "$DATA_DIR:/data" \
    -e STATUSDROP_PORT="$PORT" -e STATUSDROP_HOST=127.0.0.1 \
    -e STATUSDROP_DEV_MODE=true -e STATUSDROP_DB_PATH=/data/statusdrop.db \
    -e STATUSDROP_SESSION_SECRET="test-rollback-session-secret-32-b!!" "$img")
  for _ in $(seq 1 30); do
    if docker exec "$CID" /usr/local/bin/statusdrop health >/dev/null 2>&1; then return 0; fi
    sleep 0.25
  done
  docker logs "$CID" >&2 || true
  return 1
}

# 1. Previous release creates monitor
run_step "$PREVIOUS_IMG"
python3 - "$PORT" <<'PY'
import json, sys
from urllib.request import Request, urlopen
r = Request(f"http://127.0.0.1:{sys.argv[1]}/admin/monitors",
            data=json.dumps({"name": "Prev Mon", "kind": "http", "target": "https://example.com", "interval_s": 30}).encode(),
            headers={"Content-Type": "application/json"}, method="POST")
assert urlopen(r, timeout=5).status == 201
PY
docker rm -f "$CID" >/dev/null; CID=""

# 2. Candidate reads previous data, writes private monitor + incident
run_step "$CANDIDATE"
python3 - "$PORT" <<'PY'
import json, sys
from urllib.request import Request, urlopen
base = f"http://127.0.0.1:{sys.argv[1]}"
mons = json.loads(urlopen(base + "/admin/monitors", timeout=5).read())["monitors"]
assert [m["name"] for m in mons] == ["Prev Mon"], mons
r = Request(base + "/admin/monitors",
            data=json.dumps({"name": "Cand Priv", "kind": "tcp", "target": "10.0.0.2:5432", "interval_s": 30, "public": 0}).encode(),
            headers={"Content-Type": "application/json"}, method="POST")
assert urlopen(r, timeout=5).status == 201
PY
docker rm -f "$CID" >/dev/null; CID=""

# 3. Rollback to previous release continues serving cleanly over same SQLite
run_step "$PREVIOUS_IMG"
python3 - "$PORT" <<'PY'
import json, sys
from urllib.request import urlopen
base = f"http://127.0.0.1:{sys.argv[1]}"
mons = json.loads(urlopen(base + "/admin/monitors", timeout=5).read())["monitors"]
assert len(mons) == 2, mons
PY
docker rm -f "$CID" >/dev/null; CID=""

echo "STATUSDROP_NATIVE_PAIR_OK arch=$NATIVE candidate=$CANDIDATE"
