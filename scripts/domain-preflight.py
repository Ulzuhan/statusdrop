#!/usr/bin/env python3
"""Read-only custom hostname capacity check. Never print credentials, IDs or customer hostnames."""
import http.client
import json
import os
from pathlib import Path
import re
import sys
from urllib.parse import urlencode

def get(path, token):
    conn = http.client.HTTPSConnection("api.cloudflare.com", timeout=10)
    try:
        conn.request("GET", "/client/v4/zones" + path, headers={"Authorization": "Bearer " + token})
        reply = conn.getresponse()
        doc = json.loads(reply.read(262144))
        if reply.status != 200 or not doc.get("success") or doc.get("result") is None:
            raise ValueError("unavailable")
        return doc["result"]
    finally:
        conn.close()

def main():
    token = Path(os.environ["STATUSDROP_CF_READ_TOKEN_FILE"]).expanduser().read_text().strip()
    zone_id = os.environ.get("STATUSDROP_CF_ZONE_ID")
    if not zone_id:
        zone = os.environ["STATUSDROP_DOMAIN_ZONE"]
        zones = get("?" + urlencode({"name":zone}), token)
        if len(zones)!=1 or zones[0]["name"]!=zone or zones[0]["status"]!="active":
            raise ValueError()
        zone_id = zones[0]["id"]
        print("Plan", zones[0].get("plan",{}).get("name","unknown"))
    if not re.fullmatch("[0-9a-fA-F]{32}",zone_id):
        raise ValueError()
    base = "/" + zone_id + "/custom_hostnames/"
    q = get(base + "quota", token)
    fields = ["allocated","used","hard_cap","exceeded"]
    if any(type(q.get(k)) is not int or q[k]<0 for k in fields[:3]) or not isinstance(q.get("exceeded"),bool):
        raise ValueError()
    print(json.dumps({k:q[k] for k in fields}))
    origin = get(base + "fallback_origin",token)
    print("Fallback active", origin.get("status")=="active")
    return 0 if origin.get("status")=="active" and not q["exceeded"] and q["used"]<min(100,q["hard_cap"],q["allocated"]) else 1

if __name__=="__main__":
    try:
        sys.exit(main())
    except (OSError,ValueError,KeyError,TypeError,http.client.HTTPException):
        sys.exit("Cloudflare read check incomplete. Verify read access, zone, SaaS activation and fallback. No changes sent.")
