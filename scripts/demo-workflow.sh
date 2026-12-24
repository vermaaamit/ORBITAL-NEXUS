#!/usr/bin/env bash
set -euo pipefail

GW="${GATEWAY_URL:-http://localhost:8080}"
CELL="cell-del-001-c1"

echo "=== ORBITAL-NEXUS 16-Step 5G Degradation & Recovery Workflow ==="
echo "1. Aggregate health check:"
curl -sf "$GW/healthz" | python3 -m json.tool

echo "2. Authenticate approver (Argon2id + JWT):"
TOKEN=$(curl -sf -X POST "$GW/api/v1/auth/login" -H "Content-Type: application/json" \
  -d '{"email":"engineer@orbital-nexus.local","password":"OrbitalEng!2026"}' \
  | python3 -c "import sys,json; print(json.load(sys.stdin)['access_token'])")
AUTH=(-H "Authorization: Bearer $TOKEN" -H "Content-Type: application/json")

echo "3. List registered connections & discover capabilities:"
curl -sf "$GW/api/v1/connections" "${AUTH[@]}" | python3 -c "import sys,json; d=json.load(sys.stdin); print([(x['id'],x['status'],x['version']) for x in d])"

echo "4. Inspect topology version & nodes:"
curl -sf "$GW/api/v1/topology" "${AUTH[@]}" | python3 -c "import sys,json; t=json.load(sys.stdin); print({'version':t['version'],'nodes':len(t['nodes']),'edges':len(t['edges']),'conflicts':t['conflict_count'],'origin':t['data_origin']})"

echo "5. Inject SIMULATED 5G NR cell degradation on $CELL:"
DEGRAD=$(curl -sf -X POST "$GW/api/v1/telemetry/simulate-degradation" "${AUTH[@]}" -d "{\"element_id\":\"$CELL\"}")
echo "$DEGRAD" | python3 -m json.tool
INC_ID=$(echo "$DEGRAD" | python3 -c "import sys,json; ids=json.load(sys.stdin)['incident_ids']; print(ids[0] if ids else '')")

echo "6. Check Health/SLA snapshot:"
curl -sf "$GW/api/v1/health-sla?element_id=$CELL" "${AUTH[@]}" | python3 -m json.tool

echo "7. Run AI anomaly detection & 30-min forecast:"
curl -sf -X POST "$GW/api/v1/anomalies/detect" "${AUTH[@]}" -d "{\"element_id\":\"$CELL\"}" | python3 -m json.tool
curl -sf -X POST "$GW/api/v1/predictions/forecast" "${AUTH[@]}" -d "{\"element_id\":\"$CELL\"}" | python3 -m json.tool

echo "8. Run evidence-based RCA:"
curl -sf -X POST "$GW/api/v1/rca/analyze" "${AUTH[@]}" -d "{\"element_id\":\"$CELL\"}" | python3 -m json.tool

echo "9. Evaluate Digital Twin PRB_LOAD_BALANCE scenario:"
curl -sf -X POST "$GW/api/v1/digital-twin/evaluate" "${AUTH[@]}" -d "{\"element_id\":\"$CELL\",\"scenario_type\":\"PRB_LOAD_BALANCE\"}" | python3 -m json.tool

echo "10. Rank HACR recovery recommendations:"
curl -sf -X POST "$GW/api/v1/hacr/recommend" "${AUTH[@]}" -d "{\"element_id\":\"$CELL\"}" | python3 -m json.tool

echo "11. Policy guardrail negative check (direct-gnb MUST be rejected):"
curl -sf -X POST "$GW/api/v1/approvals" "${AUTH[@]}" \
  -d "{\"element_id\":\"$CELL\",\"action_type\":\"RAW_REBOOT\",\"controller_id\":\"direct-gnb\",\"prb_delta_pct\":10}" \
  | python3 -c "import sys,json; r=json.load(sys.stdin); print({'status':r['status'],'policy_allowed':r['policy_allowed'],'reason':r['policy_reason']}); assert r['status']=='REJECTED_BY_POLICY'"

echo "12. Submit valid HACR rank-1 approval request:"
APR_ID=$(curl -sf -X POST "$GW/api/v1/approvals" "${AUTH[@]}" \
  -d "{\"element_id\":\"$CELL\",\"incident_id\":\"$INC_ID\",\"action_type\":\"PRB_LOAD_BALANCE\",\"controller_id\":\"sim-near-rt-ric\",\"prb_delta_pct\":22,\"rationale\":\"Top HACR candidate\"}" \
  | python3 -c "import sys,json; r=json.load(sys.stdin); print(r['id'])")
echo "Created approval: $APR_ID"

echo "13. Approver approves request (creates READY action):"
ACT_ID=$(curl -sf -X POST "$GW/api/v1/approvals/$APR_ID/decision" "${AUTH[@]}" \
  -d '{"decision":"APPROVE","comment":"Approved after reviewing RCA and Twin"}' \
  | python3 -c "import sys,json; r=json.load(sys.stdin); print(r['action_id'])")
echo "Created action: $ACT_ID"

echo "14. Dry-run then live SIMULATED execution via Near-RT RIC adapter:"
curl -sf -X POST "$GW/api/v1/actions/$ACT_ID/execute" "${AUTH[@]}" -d '{"dry_run":true}' | python3 -c "import sys,json; r=json.load(sys.stdin); print('dry-run:', r['status'], r['controller_response'])"
curl -sf -X POST "$GW/api/v1/actions/$ACT_ID/execute" "${AUTH[@]}" -d '{"dry_run":false}' | python3 -c "import sys,json; r=json.load(sys.stdin); print('execute:', r['status'], r['controller_response'])"

echo "15. Verify post-action telemetry (updates incident to RECOVERED):"
curl -sf -X POST "$GW/api/v1/actions/$ACT_ID/verify" "${AUTH[@]}" -d '{}' | python3 -m json.tool

echo "16. Query AI Telecom Copilot & check audit trail:"
curl -sf -X POST "$GW/api/v1/copilot/query" "${AUTH[@]}" -d '{"prompt":"Why was cell degraded and what happened?"}' | python3 -m json.tool
curl -sf "$GW/api/v1/audit?limit=10" "${AUTH[@]}" | python3 -c "import sys,json; rows=json.load(sys.stdin); print('Recent audit entries:', [(r['action'],r['outcome'],r['source_service']) for r in rows[:6]])"
echo "=== E2E WORKFLOW COMPLETE ==="
