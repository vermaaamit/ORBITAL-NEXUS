package handlers

import (
	"net/http"

	"github.com/labstack/echo/v4"
)

// ConsoleHTML serves the built-in zero-dependency ORBITAL-NEXUS Operator Console.
// Calls live Gateway APIs and clearly distinguishes SIMULATED records from LIVE data.
func ConsoleHTML(c echo.Context) error {
	return c.HTML(http.StatusOK, operatorConsoleHTML)
}

const operatorConsoleHTML = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="UTF-8">
<meta name="viewport" content="width=device-width, initial-scale=1.0">
<title>ORBITAL-NEXUS — Telecom Intelligence Console</title>
<style>
  :root {
    --bg: #0b1020; --surface: #121a30; --surface2: #182342; --border: #253359;
    --text: #e6ecf8; --muted: #8fa3c7; --accent: #38bdf8; --ok: #22c55e;
    --warn: #f59e0b; --crit: #ef4444; --sim: #a78bfa;
  }
  * { box-sizing: border-box; }
  body { margin: 0; font-family: Inter, system-ui, -apple-system, sans-serif; background: var(--bg); color: var(--text); }
  header { display: flex; align-items: center; justify-content: space-between; padding: 14px 22px; background: var(--surface); border-bottom: 1px solid var(--border); position: sticky; top: 0; z-index: 10; }
  .brand { display: flex; align-items: center; gap: 10px; font-weight: 700; letter-spacing: 0.4px; font-size: 16px; }
  .badge { font-size: 11px; padding: 2px 8px; border-radius: 999px; font-weight: 600; border: 1px solid currentColor; }
  .badge-sim { color: var(--sim); background: rgba(167,139,250,0.12); }
  .badge-ok { color: var(--ok); background: rgba(34,197,94,0.12); }
  .badge-warn { color: var(--warn); background: rgba(245,158,11,0.12); }
  .badge-crit { color: var(--crit); background: rgba(239,68,68,0.12); }
  .auth-bar { display: flex; align-items: center; gap: 8px; font-size: 13px; }
  input, select, button, textarea { background: var(--surface2); color: var(--text); border: 1px solid var(--border); border-radius: 6px; padding: 6px 10px; font-size: 13px; }
  button { cursor: pointer; background: #1e3a5f; border-color: #2f5c8f; font-weight: 600; }
  button:hover { background: #274c7d; }
  button.primary { background: #0284c7; border-color: #38bdf8; }
  button.danger { background: #7f1d1d; border-color: #ef4444; }
  .layout { display: grid; grid-template-columns: 220px 1fr; min-height: calc(100vh - 57px); }
  nav { background: var(--surface); border-right: 1px solid var(--border); padding: 14px 10px; display: flex; flex-direction: column; gap: 4px; }
  nav button { text-align: left; background: transparent; border: 1px solid transparent; padding: 9px 12px; color: var(--muted); border-radius: 8px; }
  nav button.active, nav button:hover { background: var(--surface2); color: var(--text); border-color: var(--border); }
  main { padding: 20px 24px; overflow-x: auto; }
  .cards { display: grid; grid-template-columns: repeat(auto-fit, minmax(175px, 1fr)); gap: 14px; margin-bottom: 18px; }
  .card { background: var(--surface); border: 1px solid var(--border); border-radius: 10px; padding: 14px 16px; }
  .card .label { color: var(--muted); font-size: 12px; margin-bottom: 6px; }
  .card .value { font-size: 26px; font-weight: 700; }
  .panel { background: var(--surface); border: 1px solid var(--border); border-radius: 10px; padding: 16px; margin-bottom: 16px; }
  .panel h2 { margin: 0 0 12px; font-size: 15px; display: flex; align-items: center; justify-content: space-between; }
  table { width: 100%; border-collapse: collapse; font-size: 13px; }
  th, td { text-align: left; padding: 8px 10px; border-bottom: 1px solid var(--border); vertical-align: top; }
  th { color: var(--muted); font-weight: 600; font-size: 12px; }
  pre { background: #070b16; border: 1px solid var(--border); border-radius: 8px; padding: 12px; overflow: auto; font-size: 12px; max-height: 360px; }
  .row { display: flex; flex-wrap: wrap; gap: 8px; align-items: center; margin-bottom: 10px; }
  .hidden { display: none; }
</style>
</head>
<body>
<header>
  <div class="brand">
    <span>ORBITAL-NEXUS</span>
    <span class="badge badge-sim">SIMULATED DATA MODE</span>
    <span id="healthBadge" class="badge badge-warn">checking...</span>
  </div>
  <div class="auth-bar" id="authBar">
    <input id="email" type="email" value="engineer@orbital-nexus.local" style="width:210px" placeholder="Email">
    <input id="password" type="password" value="OrbitalEng!2026" style="width:140px" placeholder="Password">
    <button class="primary" onclick="login()">Sign In</button>
    <span id="userLabel" style="color:var(--muted)"></span>
  </div>
</header>
<div class="layout">
  <nav id="nav">
    <button class="active" onclick="showTab('overview', this)">Overview &amp; Workflow</button>
    <button onclick="showTab('topology', this)">Inventory &amp; Topology</button>
    <button onclick="showTab('alarms', this)">KPIs, Alarms &amp; Incidents</button>
    <button onclick="showTab('intelligence', this)">AI, RCA, Twin &amp; HACR</button>
    <button onclick="showTab('operations', this)">Approvals &amp; Actions</button>
    <button onclick="showTab('connections', this)">Connection Manager</button>
    <button onclick="showTab('copilot', this)">AI Telecom Copilot</button>
    <button onclick="showTab('audit', this)">Audit Trail</button>
  </nav>
  <main>
    <section id="tab-overview">
      <div class="cards" id="kpiCards"></div>
      <div class="panel">
        <h2>
          <span>Platform Services Status</span>
          <div class="row" style="margin:0">
            <button onclick="refreshAll()">Refresh All</button>
            <button class="primary" onclick="runDegradationSim()">Simulate 5G Cell Degradation</button>
          </div>
        </h2>
        <div id="serviceHealth"></div>
      </div>
      <div class="panel">
        <h2>End-to-End 5G Degradation Workflow Log</h2>
        <pre id="workflowLog">Sign in (default approver pre-filled) and click "Simulate 5G Cell Degradation" or explore tabs on the left.</pre>
      </div>
    </section>
    <section id="tab-topology" class="hidden">
      <div class="panel"><h2>Network Inventory <span class="badge badge-sim">SIMULATED</span></h2><div id="inventoryTable"></div></div>
      <div class="panel"><h2>Topology Relationships &amp; Provenance</h2><div id="topologyTable"></div></div>
    </section>
    <section id="tab-alarms" class="hidden">
      <div class="panel"><h2>Recent KPI Telemetry Samples</h2><div id="kpiTable"></div></div>
      <div class="panel"><h2>Active Alarms</h2><div id="alarmsTable"></div></div>
      <div class="panel"><h2>Incidents</h2><div id="incidentsTable"></div></div>
    </section>
    <section id="tab-intelligence" class="hidden">
      <div class="panel">
        <h2><span>Intelligence Pipeline (Anomaly, Forecast, RCA, Digital Twin, HACR)</span><button class="primary" onclick="runIntelligence()">Run Analysis for gNB-DEL-001-C1</button></h2>
        <pre id="intelligenceOut">Click "Run Analysis for gNB-DEL-001-C1" to generate evidence-based RCA, Digital Twin evaluation, and HACR recovery ranking.</pre>
      </div>
      <div class="panel"><h2>Registered Models &amp; Policies</h2><div id="policiesTable"></div></div>
    </section>
    <section id="tab-operations" class="hidden">
      <div class="panel"><h2>Pending &amp; Decided Approvals</h2><div id="approvalsTable"></div></div>
      <div class="panel"><h2>Action Executions &amp; Post-Action Verification</h2><div id="actionsTable"></div></div>
      <div class="panel"><h2>Registered Controller Adapters</h2><div id="controllersTable"></div></div>
    </section>
    <section id="tab-connections" class="hidden">
      <div class="panel"><h2>External Platforms &amp; Capability Discovery</h2><div id="connectionsTable"></div></div>
    </section>
    <section id="tab-copilot" class="hidden">
      <div class="panel">
        <h2>AI Telecom Copilot (Governed, Evidence-Backed)</h2>
        <div class="row">
          <input id="copilotPrompt" style="flex:1;min-width:260px" value="Why is cell gNB-DEL-001-C1 degraded and what recovery action is recommended?">
          <button class="primary" onclick="askCopilot()">Ask Copilot</button>
        </div>
        <pre id="copilotOut">Ask about alarms, incidents, RCA evidence, pending approvals, or recovery actions.</pre>
      </div>
    </section>
    <section id="tab-audit" class="hidden">
      <div class="panel"><h2>Immutable Audit Trail</h2><div id="auditTable"></div></div>
    </section>
  </main>
</div>
<script>
let token = localStorage.getItem('orbital_token') || '';
let user = JSON.parse(localStorage.getItem('orbital_user') || 'null');

function headers() {
  const h = {'Content-Type': 'application/json'};
  if (token) h['Authorization'] = 'Bearer ' + token;
  return h;
}
async function api(path, opts = {}) {
  const res = await fetch(path, {...opts, headers: {...headers(), ...(opts.headers || {})}});
  const text = await res.text();
  let data; try { data = JSON.parse(text); } catch { data = text; }
  if (!res.ok) throw new Error(typeof data === 'object' ? JSON.stringify(data) : data);
  return data;
}
function log(msg) {
  const el = document.getElementById('workflowLog');
  el.textContent = '[' + new Date().toISOString() + '] ' + msg + '\n' + el.textContent;
}
function showTab(name, btn) {
  document.querySelectorAll('main section').forEach(s => s.classList.add('hidden'));
  document.getElementById('tab-' + name).classList.remove('hidden');
  document.querySelectorAll('nav button').forEach(b => b.classList.remove('active'));
  btn.classList.add('active');
}
function table(rows, cols) {
  if (!rows || !rows.length) return '<p style="color:var(--muted)">No records yet.</p>';
  return '<table><thead><tr>' + cols.map(c => '<th>' + c[0] + '</th>').join('') + '</tr></thead><tbody>' +
    rows.map(r => '<tr>' + cols.map(c => '<td>' + (c[2] ? c[2](r) : (r[c[1]] ?? '')) + '</td>').join('') + '</tr>').join('') +
    '</tbody></table>';
}
async function login() {
  try {
    const res = await api('/api/v1/auth/login', {method:'POST', body: JSON.stringify({
      email: document.getElementById('email').value,
      password: document.getElementById('password').value
    })});
    token = res.access_token; user = res.user;
    localStorage.setItem('orbital_token', token);
    localStorage.setItem('orbital_user', JSON.stringify(user));
    document.getElementById('userLabel').textContent = user.email + ' (' + user.roles.join(',') + ')';
    log('Authenticated as ' + user.email);
    await refreshAll();
  } catch (e) { log('Login failed: ' + e.message); alert('Login failed: ' + e.message); }
}
async function refreshAll() {
  try {
    const h = await api('/healthz');
    const hb = document.getElementById('healthBadge');
    hb.textContent = 'gateway: ' + h.status;
    hb.className = 'badge ' + (h.status === 'ok' ? 'badge-ok' : 'badge-warn');
    document.getElementById('serviceHealth').innerHTML = table(
      Object.entries(h.services || {}).map(([k,v]) => ({service:k, status:v})),
      [['Module','service'],['Status','status', r => '<span class="badge '+(r.status==='ok'?'badge-ok':'badge-crit')+'">'+r.status+'</span>']]
    );
  } catch (e) { log('Health check error: ' + e.message); }

  const [inv, topo, kpis, alarms, inc, pol, app, act, ctrl, conns, audit] = await Promise.all([
    api('/api/v1/inventory').catch(()=>[]),
    api('/api/v1/topology').catch(()=>({edges:[]})),
    api('/api/v1/kpis').catch(()=>[]),
    api('/api/v1/alarms').catch(()=>[]),
    api('/api/v1/incidents').catch(()=>[]),
    api('/api/v1/policies').catch(()=>[]),
    api('/api/v1/approvals').catch(()=>[]),
    api('/api/v1/actions').catch(()=>[]),
    api('/api/v1/controllers').catch(()=>[]),
    api('/api/v1/connections').catch(()=>[]),
    api('/api/v1/audit?limit=40').catch(()=>[])
  ]);

  document.getElementById('kpiCards').innerHTML = [
    ['Network Elements', inv.length],
    ['Topology Edges', (topo.edges||[]).length],
    ['Active Alarms', alarms.filter(a=>a.status!=='CLEARED').length],
    ['Open Incidents', inc.filter(i=>i.status!=='RECOVERED' && i.status!=='CLOSED').length],
    ['Pending Approvals', app.filter(a=>a.status==='PENDING').length],
    ['Connections', conns.length]
  ].map(([l,v]) => '<div class="card"><div class="label">'+l+'</div><div class="value">'+v+'</div></div>').join('');

  document.getElementById('inventoryTable').innerHTML = table(inv, [['ID','id'],['Type','element_type'],['Name','name'],['Vendor','vendor'],['Status','status'],['Origin','data_origin',r=>'<span class="badge badge-sim">'+r.data_origin+'</span>']]);
  document.getElementById('topologyTable').innerHTML = table(topo.edges||[], [['From','source_id'],['Relation','relationship'],['To','target_id'],['Source','provenance'],['Confidence','confidence'],['Conflict','conflict_flag']]);
  document.getElementById('kpiTable').innerHTML = table(kpis.slice(0,25), [['Element','element_id'],['Metric','metric_name'],['Value','value'],['Unit','unit'],['Quality','quality'],['Origin','data_origin'],['Timestamp','timestamp']]);
  document.getElementById('alarmsTable').innerHTML = table(alarms, [['ID','id'],['Element','element_id'],['Severity','severity',r=>'<span class="badge '+(r.severity==='CRITICAL'?'badge-crit':'badge-warn')+'">'+r.severity+'</span>'],['Code','code'],['Status','status'],['Count','occurrence_count'],['Summary','summary']]);
  document.getElementById('incidentsTable').innerHTML = table(inc, [['ID','id'],['Element','element_id'],['Severity','severity'],['Status','status'],['Summary','summary'],['Updated','updated_at']]);
  document.getElementById('policiesTable').innerHTML = table(pol, [['ID','id'],['Name','name'],['Effect','effect'],['Max PRB %','max_prb_delta_pct'],['Require Approval','require_approval'],['Enabled','enabled']]);
  document.getElementById('approvalsTable').innerHTML = table(app, [
    ['ID','id'],['Target','element_id'],['Action','action_type'],['Controller','controller_id'],['Status','status'],
    ['Decision','id', r => r.status==='PENDING' ? '<button class="primary" onclick="decide(\''+r.id+'\',\'APPROVE\')">Approve</button> <button class="danger" onclick="decide(\''+r.id+'\',\'REJECT\')">Reject</button>' : (r.decided_by || '-')]
  ]);
  document.getElementById('actionsTable').innerHTML = table(act, [
    ['ID','id'],['Target','element_id'],['Action','action_type'],['Controller','controller_id'],['Status','status'],['Verification','verification_outcome'],
    ['Controls','id', r => r.status==='READY' ? '<button class="primary" onclick="execAction(\''+r.id+'\',false)">Execute</button>' : (r.status==='EXECUTED' ? '<button onclick="verifyAction(\''+r.id+'\')">Verify</button>' : '')]
  ]);
  document.getElementById('controllersTable').innerHTML = table(ctrl, [['ID','id'],['Interface','interface_type'],['Version','version'],['Modes','modes',r=>(r.supported_modes||[]).join(', ')],['Origin','data_origin']]);
  document.getElementById('connectionsTable').innerHTML = table(conns, [['ID','id'],['Name','name'],['Domain','domain_type'],['Protocol','protocol'],['Secret Ref','secret_ref'],['Version','version'],['Status','status'],['Capabilities','capabilities',r=>(r.capabilities||[]).join(', ')]]);
  document.getElementById('auditTable').innerHTML = table(audit, [['Time','timestamp'],['Actor','actor'],['Action','action'],['Resource','resource_id'],['Outcome','outcome'],['Service','source_service'],['Corr ID','correlation_id']]);
}
async function runDegradationSim() {
  try {
    const res = await api('/api/v1/telemetry/simulate-degradation', {method:'POST', body: JSON.stringify({element_id: 'cell-del-001-c1'})});
    log('Simulated 5G cell degradation on cell-del-001-c1: ' + JSON.stringify(res));
    await refreshAll();
  } catch (e) { log('Simulation failed (sign in as operator/approver/admin): ' + e.message); }
}
async function runIntelligence() {
  try {
    const rca = await api('/api/v1/rca/analyze', {method:'POST', body: JSON.stringify({element_id: 'cell-del-001-c1'})});
    const twin = await api('/api/v1/digital-twin/evaluate', {method:'POST', body: JSON.stringify({element_id: 'cell-del-001-c1', scenario_type: 'PRB_LOAD_BALANCE'})});
    const hacr = await api('/api/v1/hacr/recommend', {method:'POST', body: JSON.stringify({element_id: 'cell-del-001-c1'})});
    document.getElementById('intelligenceOut').textContent = JSON.stringify({rca, twin, hacr}, null, 2);
    log('Completed RCA, Digital Twin, and HACR evaluation for cell-del-001-c1');
  } catch (e) { document.getElementById('intelligenceOut').textContent = e.message; }
}
async function decide(id, decision) {
  try {
    await api('/api/v1/approvals/' + id + '/decision', {method:'POST', body: JSON.stringify({decision, comment: 'UI operator decision'})});
    log('Approval ' + id + ' -> ' + decision);
    await refreshAll();
  } catch (e) { alert(e.message); }
}
async function execAction(id, dryRun) {
  try {
    await api('/api/v1/actions/' + id + '/execute', {method:'POST', body: JSON.stringify({dry_run: dryRun})});
    log('Executed action ' + id);
    await refreshAll();
  } catch (e) { alert(e.message); }
}
async function verifyAction(id) {
  try {
    await api('/api/v1/actions/' + id + '/verify', {method:'POST', body: '{}'});
    log('Verified action ' + id);
    await refreshAll();
  } catch (e) { alert(e.message); }
}
async function askCopilot() {
  try {
    const res = await api('/api/v1/copilot/query', {method:'POST', body: JSON.stringify({prompt: document.getElementById('copilotPrompt').value})});
    document.getElementById('copilotOut').textContent = JSON.stringify(res, null, 2);
  } catch (e) { document.getElementById('copilotOut').textContent = e.message; }
}
if (user) document.getElementById('userLabel').textContent = user.email + ' (' + (user.roles||[]).join(',') + ')';
refreshAll();
</script>
</body>
</html>`
