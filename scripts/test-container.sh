#!/usr/bin/env bash
# Smoke, dual-visibility, uid 10001, read-only rootfs, and cold-restart persistence suite
# against the exact gated OCI runtime ID.
set -euo pipefail

: "${STATUSDROP_TEST_IMAGE:?exact verified OCI runtime ID required}"
[[ "$STATUSDROP_TEST_IMAGE" =~ ^sha256:[a-f0-9]{64}$ ]] || exit 2

PORT="${STATUSDROP_CONTAINER_TEST_PORT:-13499}"
DATA_DIR="$(mktemp -d)"
# The runner is not root, so it cannot hand the directory to uid 10001: open it
# instead (as LinkUp does) and let the container keep running as 10001.
chmod 0777 "$DATA_DIR"
CID=""

cleanup() {
  if [ -n "$CID" ]; then
    docker rm -f "$CID" >/dev/null 2>&1 || true
  fi
  rm -rf "$DATA_DIR"
}
trap cleanup EXIT

start_container() {
  CID=$(docker run -d --rm \
    --network host \
    --read-only \
    --cap-drop ALL \
    --security-opt no-new-privileges:true \
    --tmpfs /tmp:rw,noexec,nosuid,nodev,size=16m,mode=0700,uid=10001,gid=10001 \
    -v "$DATA_DIR:/data" \
    -e STATUSDROP_PORT="$PORT" \
    -e STATUSDROP_HOST=127.0.0.1 \
    -e STATUSDROP_DEV_MODE=true \
    -e STATUSDROP_DB_PATH=/data/statusdrop.db \
    -e STATUSDROP_SESSION_SECRET="test-ci-session-secret-32-bytes-min!" \
    "$STATUSDROP_TEST_IMAGE")

  for _ in $(seq 1 30); do
    if docker exec "$CID" /usr/local/bin/statusdrop health >/dev/null 2>&1; then
      return 0
    fi
    sleep 0.25
  done
  docker logs "$CID" >&2 || true
  echo "container failed to become healthy" >&2
  return 1
}

start_container

# Verify public vs private monitors and persistence across cold restart
python3 - "$PORT" <<'PY'
import json
import sys
from urllib.request import Request, urlopen
from urllib.error import HTTPError

base = f"http://127.0.0.1:{sys.argv[1]}"

def req(method, path, body=None):
    data = None if body is None else json.dumps(body).encode()
    headers = {"Content-Type": "application/json"} if data is not None else {}
    r = Request(base + path, data=data, headers=headers, method=method)
    with urlopen(r, timeout=5) as resp:
        return resp.status, json.loads(resp.read())

st, hz = req("GET", "/healthz")
assert st == 200 and hz["status"] == "ok", (st, hz)

st, pub = req("POST", "/admin/monitors", {"name": "Public API", "kind": "http", "target": "https://example.com", "interval_s": 30, "public": 1})
assert st == 201 and pub["public"] == 1
st, priv = req("POST", "/admin/monitors", {"name": "Internal DB", "kind": "tcp", "target": "10.0.0.5:5432", "interval_s": 30, "public": 0})
assert st == 201 and priv["public"] == 0

_, status = req("GET", "/api/status.json")
ids = [m["id"] for m in status["monitors"]]
assert pub["id"] in ids and priv["id"] not in ids, ids

try:
    urlopen(base + f"/badge/{priv['id']}.svg", timeout=5)
    raise AssertionError("expected 404 for private badge")
except HTTPError as exc:
    assert exc.code == 404, exc.code
PY

# Cold restart on the exact same /data SQLite volume
docker rm -f "$CID" >/dev/null
CID=""
start_container

python3 - "$PORT" <<'PY'
import json
import sys
from urllib.request import urlopen

base = f"http://127.0.0.1:{sys.argv[1]}"
with urlopen(base + "/admin/monitors", timeout=5) as resp:
    mons = json.loads(resp.read())["monitors"]
names = {m["name"]: m["public"] for m in mons}
assert names == {"Public API": 1, "Internal DB": 0}, names
PY

echo "STATUSDROP_CONTAINER_OK image=$STATUSDROP_TEST_IMAGE"
