package main

import (
	"net/http"
)

func (s *Server) handleAdminDashboard(w http.ResponseWriter, r *http.Request) {
	w.Header().Set("Content-Type", "text/html; charset=utf-8")
	w.Header().Set("Cache-Control", "no-store")
	_, _ = w.Write([]byte(adminDashboardHTML))
}

const adminDashboardHTML = `<!doctype html>
<html lang="en">
<head>
<meta charset="utf-8" />
<meta name="viewport" content="width=device-width,initial-scale=1" />
<link rel="icon" href="data:image/svg+xml,%3Csvg xmlns='http://www.w3.org/2000/svg' viewBox='0 0 100 100'%3E%3Crect width='100' height='100' rx='22' fill='%23060d10'/%3E%3Cg transform='translate(12.5 13.3) scale(.75)' fill='none' stroke-linecap='round' stroke-linejoin='round' stroke-width='6'%3E%3Cpath d='M71 23.2A34 34 0 1 1 29 23.2' stroke='%234fd8eb'/%3E%3Cpath d='M38 64V38L62 64V10' stroke='%23e8f3f6'/%3E%3C/g%3E%3C/svg%3E">
<title>NEVERDARK · Owner Console</title>
<style>
  :root{
    color-scheme:dark;
    --bg:#060d10; --side:#0a1418; --card:#0d1a1f; --card2:#10222a;
    --border:#14262c; --gold:#4fd8eb; --gold2:#8ae8f5; --goldDim:rgba(79,216,235,.14);
    --text:#e8f3f6; --muted:#7f9aa2; --ok:#4ade80; --warn:#fbbf24; --bad:#f87171;
  }
  *{box-sizing:border-box}
  body{margin:0;background:radial-gradient(1200px 600px at 75% -10%,rgba(79,216,235,.10),transparent 60%),var(--bg);color:var(--text);font-family:Inter,system-ui,-apple-system,sans-serif;min-height:100vh;display:flex}
  .sidebar{width:236px;background:linear-gradient(180deg,#0b171c 0%,#060d10 100%);border-right:1px solid var(--border);display:flex;flex-direction:column;padding:20px 14px;position:fixed;top:0;bottom:0;left:0;z-index:30;transition:transform .2s}
  .brand{display:flex;flex-direction:column;align-items:center;gap:8px;padding:6px 0 18px;border-bottom:1px solid rgba(79,216,235,.16);margin-bottom:14px}
  .logo{width:52px;height:52px;display:grid;place-items:center;border-radius:14px;box-shadow:0 0 22px rgba(79,216,235,.22)}
  .brand-name{letter-spacing:.2em;font-size:12px;font-weight:700;color:var(--gold2)}
  .nav{display:flex;flex-direction:column;gap:4px;overflow-y:auto;flex:1}
  .nav button{background:none;border:1px solid transparent;color:var(--muted);padding:10px 12px;border-radius:10px;display:flex;align-items:center;justify-content:space-between;font-size:13px;font-weight:600;cursor:pointer;text-align:left;transition:.15s}
  .nav button:hover{color:var(--text);background:rgba(79,216,235,.06)}
  .nav button.active{color:var(--gold2);background:linear-gradient(90deg,rgba(79,216,235,.20),rgba(79,216,235,.04));border-color:rgba(79,216,235,.35)}
  .side-foot{margin-top:12px;padding:12px;border-radius:12px;background:var(--card);border:1px solid var(--border);font-size:11.5px}
  .dot{display:inline-block;width:8px;height:8px;border-radius:50%;background:var(--ok);margin-right:6px;box-shadow:0 0 8px var(--ok)}
  .main{flex:1;margin-left:236px;padding:20px 26px 40px;max-width:1380px}
  .topbar{display:flex;justify-content:space-between;align-items:center;gap:14px;flex-wrap:wrap;padding-bottom:16px;border-bottom:1px solid rgba(79,216,235,.18);margin-bottom:18px}
  .title{font-size:21px;font-weight:700;color:var(--gold2);letter-spacing:.02em}
  .subtitle{font-size:12.5px;color:var(--muted);margin-top:2px}
  .top-actions{display:flex;align-items:center;gap:10px;flex-wrap:wrap}
  .pill{display:inline-flex;align-items:center;gap:6px;padding:6px 12px;border-radius:999px;background:var(--card);border:1px solid var(--border);font-size:12px;color:var(--text)}
  .auth-box{display:flex;gap:6px;align-items:center;flex-wrap:wrap}
  input,select,textarea{background:var(--card);border:1px solid var(--border);color:var(--text);padding:8px 10px;border-radius:8px;font-size:12.5px;outline:none}
  input:focus,textarea:focus{border-color:var(--gold)}
  .btn{background:linear-gradient(180deg,#5ce0f2,#33c3d8);color:#052830;border:0;border-radius:9px;padding:8px 13px;font-weight:700;font-size:12.5px;cursor:pointer}
  .btn.sec{background:var(--card2);color:var(--text);border:1px solid var(--border)}
  .btn.bad{background:rgba(248,113,113,.15);color:var(--bad);border:1px solid rgba(248,113,113,.38)}
  .kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(210px,1fr));gap:14px;margin-bottom:16px}
  .kpi{background:linear-gradient(180deg,#0f1e24,#0a1519);border:1px solid var(--border);border-radius:14px;padding:15px 16px;position:relative;overflow:hidden;cursor:pointer;text-align:left;width:100%;font-family:inherit;transition:border-color .16s,transform .16s,box-shadow .16s}
  .kpi:hover,.kpi:focus-visible{border-color:rgba(79,216,235,.55);transform:translateY(-2px);box-shadow:0 8px 24px rgba(79,216,235,.12);outline:none}
  .kpi:active{transform:translateY(0)}
  .globe-wrap{position:relative;width:100%;height:210px;display:flex;align-items:center;justify-content:center;border-radius:10px;background:radial-gradient(circle at 50% 50%,rgba(79,216,235,.10),transparent 68%);overflow:hidden}
  .globe-tip{position:absolute;pointer-events:none;background:rgba(6,13,16,.92);border:1px solid rgba(79,216,235,.45);color:var(--text);font-size:11.5px;padding:4px 8px;border-radius:6px;white-space:nowrap;transform:translate(-50%,-130%);z-index:5}
  .globe-hint{position:absolute;bottom:6px;right:10px;font-size:10.5px;color:var(--muted);pointer-events:none}
  .kpi-val{font-size:26px;font-weight:800;color:var(--text);letter-spacing:-.02em}
  .kpi-lbl{font-size:12px;color:var(--muted);margin-top:3px;display:flex;justify-content:space-between}
  .kpi-up{color:var(--ok);font-weight:600}
  .mid-grid{display:grid;grid-template-columns:1.35fr 1fr;gap:14px;margin-bottom:16px}
  .bot-grid{display:grid;grid-template-columns:1.35fr 1fr;gap:14px}
  .card{background:linear-gradient(180deg,#0e1d22,#091418);border:1px solid var(--border);border-radius:14px;padding:16px}
  .card-h{display:flex;justify-content:space-between;align-items:center;margin-bottom:12px;font-size:14.5px;font-weight:700;color:var(--text)}
  .chips{display:flex;gap:4px}
  .chip{background:var(--card2);border:1px solid var(--border);color:var(--muted);padding:4px 9px;border-radius:7px;font-size:11px;cursor:pointer}
  .chip.on{background:var(--gold);color:#052830;border-color:var(--gold);font-weight:700}
  table{width:100%;border-collapse:collapse;font-size:12.5px}
  th{text-align:left;color:var(--muted);font-weight:600;padding:8px 6px;border-bottom:1px solid var(--border)}
  td{padding:10px 6px;border-bottom:1px solid rgba(20,38,44,.6)}
  .avatar{width:28px;height:28px;border-radius:50%;display:inline-grid;place-items:center;background:var(--goldDim);border:1px solid rgba(79,216,235,.38);color:var(--gold2);font-size:11px;font-weight:700;margin-right:8px}
  .badge{display:inline-block;padding:2px 8px;border-radius:999px;font-size:11px;font-weight:700}
  .b-ok{background:rgba(74,222,128,.14);color:var(--ok)}
  .b-warn{background:rgba(251,191,36,.16);color:var(--warn)}
  .b-bad{background:rgba(248,113,113,.16);color:var(--bad)}
  .b-mut{background:rgba(255,255,255,.07);color:var(--muted)}
  .qa{display:grid;grid-template-columns:1fr 1fr;gap:10px}
  .qa button{background:linear-gradient(180deg,#10222a,#0b171c);border:1px solid rgba(79,216,235,.3);border-radius:12px;padding:18px 12px;color:var(--text);font-weight:600;font-size:12.5px;cursor:pointer;display:flex;flex-direction:column;align-items:center;gap:8px;transition:.15s}
  .qa button:hover{border-color:var(--gold);background:rgba(79,216,235,.12)}
  .hide{display:none!important}
  .mob-menu{display:none;background:var(--card);border:1px solid var(--border);color:var(--gold2);padding:7px 11px;border-radius:8px;cursor:pointer}
  .claim-card{background:var(--card2);border:1px solid var(--border);border-radius:12px;padding:14px;margin-bottom:10px}
  .look{background:#081115;border:1px solid var(--border);padding:8px 10px;border-radius:8px;font-size:12px;margin:8px 0}
  @media(max-width:960px){
    .sidebar{transform:translateX(-100%)}
    .sidebar.open{transform:translateX(0)}
    .main{margin-left:0;padding:14px}
    .mid-grid,.bot-grid{grid-template-columns:1fr}
    .mob-menu{display:inline-flex}
  }
</style>
</head>
<body>
  <aside class="sidebar" id="sidebar">
    <div class="brand">
      <div class="logo"><svg width="52" height="52" viewBox="0 0 100 100" role="img" aria-label="NEVERDARK logo"><rect x="2" y="2" width="96" height="96" rx="24" fill="#0d1a1f" stroke="#1b434d" stroke-width="3"/><g transform="translate(12.5 13.3) scale(.75)" fill="none" stroke-linecap="round" stroke-linejoin="round" stroke-width="6.2"><path d="M71 23.2A34 34 0 1 1 29 23.2" stroke="#4fd8eb"/><path d="M38 64V38L62 64V10" stroke="#e8f3f6"/></g></svg></div>
      <div class="brand-name">NEVERDARK</div>
    </div>
    <nav class="nav" id="nav">
      <button class="active" data-t="dashboard" onclick="go('dashboard')"><span>Dashboard</span></button>
      <button data-t="payments" onclick="go('payments')"><span>Payments</span><span id="navBadge"></span></button>
      <button data-t="orders" onclick="go('orders')"><span>Subscriptions</span></button>
      <button data-t="customers" onclick="go('customers')"><span>Users</span></button>
      <button data-t="nodes" onclick="go('nodes')"><span>Servers &amp; Nodes</span></button>
      <button data-t="codes" onclick="go('codes')"><span>Codes &amp; Vouchers</span></button>
      <button data-t="settings" onclick="go('settings')"><span>Settings</span></button>
      <button data-t="audit" onclick="go('audit')"><span>Audit Logs</span></button>
    </nav>
    <div class="side-foot">
      <div><span class="dot"></span><b id="sysState">All Systems Online</b></div>
      <div class="subtitle" id="lastSync" style="margin-top:4px">Waiting for unlock</div>
    </div>
  </aside>

  <main class="main">
    <header class="topbar">
      <div style="display:flex;align-items:center;gap:10px">
        <button class="mob-menu" onclick="document.getElementById('sidebar').classList.toggle('open')">☰</button>
        <svg width="26" height="26" viewBox="0 0 100 100" aria-hidden="true" style="flex:none"><rect x="2" y="2" width="96" height="96" rx="24" fill="#0d1a1f" stroke="#1b434d" stroke-width="3"/><g transform="translate(12.5 13.3) scale(.75)" fill="none" stroke-linecap="round" stroke-linejoin="round" stroke-width="6.2"><path d="M71 23.2A34 34 0 1 1 29 23.2" stroke="#4fd8eb"/><path d="M38 64V38L62 64V10" stroke="#e8f3f6"/></g></svg>
        <div>
          <div class="title">NEVERDARK · Owner Console</div>
          <div class="subtitle">Secure. Private. Unrestricted.</div>
        </div>
      </div>
      <div class="top-actions">
        <span class="pill"><span class="dot"></span>System Healthy</span>
        <button class="pill" onclick="go('payments')" style="cursor:pointer">🔔 <span id="bellCount">0</span></button>
        <div class="auth-box">
          <input id="sec" type="password" autocomplete="new-password" placeholder="Admin Secret" style="width:165px" />
          <input id="totp" type="text" autocomplete="one-time-code" inputmode="numeric" maxlength="6" placeholder="TOTP" style="width:72px" />
          <button class="btn" onclick="unlock()">Unlock</button>
        </div>
      </div>
    </header>

    <section id="view-dashboard" class="pane">
      <div class="kpis">
        <button type="button" class="kpi" onclick="go('customers')" title="Open Customers"><div class="kpi-val" id="kUsers">—</div><div class="kpi-lbl"><span>Total Users</span><span class="kpi-up" id="kActive">0 active</span></div><svg viewBox="0 0 200 32" width="100%" height="28"><path d="M0,28 Q35,20 70,22 T140,12 T200,4" fill="none" stroke="#4fd8eb" stroke-width="2"/></svg></button>
        <button type="button" class="kpi" onclick="go('payments')" title="Review Pending Claims"><div class="kpi-val" id="kClaims">—</div><div class="kpi-lbl"><span>Pending Claims</span><span class="kpi-up">10s auto-poll →</span></div><svg viewBox="0 0 200 32" width="100%" height="28"><path d="M0,26 Q40,12 90,18 T150,8 T200,10" fill="none" stroke="#4fd8eb" stroke-width="2"/></svg></button>
        <button type="button" class="kpi" onclick="go('nodes')" title="Open Exit Nodes"><div class="kpi-val" id="kNodes">—</div><div class="kpi-lbl"><span>Exit Nodes</span><span class="kpi-up">VLESS / Reality →</span></div><svg viewBox="0 0 200 32" width="100%" height="28"><path d="M0,18 Q50,16 100,14 T200,10" fill="none" stroke="#4fd8eb" stroke-width="2"/></svg></button>
        <button type="button" class="kpi" onclick="go('orders')" title="Open Order History &amp; Revenue"><div class="kpi-val" id="kRev">—</div><div class="kpi-lbl"><span>Confirmed Revenue</span><span class="kpi-up" id="kRevSub">Manual Ledger →</span></div><svg viewBox="0 0 200 32" width="100%" height="28"><path d="M0,28 Q45,25 95,18 T160,11 T200,3" fill="none" stroke="#4fd8eb" stroke-width="2"/></svg></button>
      </div>

      <div class="mid-grid">
        <div class="card">
          <div class="card-h">
            <span>Orders &amp; Revenue Overview</span>
            <div class="chips"><button class="chip on" onclick="setRange(7,this)">7d</button><button class="chip" onclick="setRange(14,this)">14d</button><button class="chip" onclick="setRange(30,this)">30d</button></div>
          </div>
          <svg id="revChart" viewBox="0 0 600 190" width="100%" height="185">
            <text x="300" y="95" text-anchor="middle" fill="#978e7f" font-size="13">Unlock to load live order history</text>
          </svg>
        </div>

        <div class="card">
          <div class="card-h"><span>Global Connection Map</span><button type="button" class="badge b-mut" id="mapBadge" onclick="go('nodes')" style="cursor:pointer;border:0">0 Nodes</button></div>
          <div class="globe-wrap" id="globeWrap">
            <canvas id="globeCanvas" width="380" height="210" style="width:100%;height:100%;cursor:grab;touch-action:none"></canvas>
            <div id="globeTip" class="globe-tip hide"></div>
            <div class="globe-hint">Drag to rotate</div>
          </div>
        </div>
      </div>

      <div class="bot-grid">
        <div class="card">
          <div class="card-h"><span>Recent Users</span><button class="btn sec" onclick="go('customers')">View All →</button></div>
          <table><thead><tr><th>User Key</th><th>Plan</th><th>Status</th><th>Days Left</th></tr></thead><tbody id="recentUsersBody"><tr><td colspan="4" class="subtitle">Unlock to load live accounts</td></tr></tbody></table>
        </div>
        <div class="card">
          <div class="card-h"><span>Quick Actions</span></div>
          <div class="qa">
            <button onclick="go('payments')"><span>💳</span>Review Claims</button>
            <button onclick="go('customers')"><span>👥</span>Manage Users</button>
            <button onclick="go('nodes')"><span>🖥️</span>Control Servers</button>
            <button onclick="go('settings')"><span>⚙️</span>Update Settings</button>
          </div>
        </div>
      </div>
    </section>

    <section id="view-payments" class="pane hide"></section>
    <section id="view-orders" class="pane hide"></section>
    <section id="view-customers" class="pane hide"></section>
    <section id="view-nodes" class="pane hide"></section>
    <section id="view-codes" class="pane hide"></section>
    <section id="view-settings" class="pane hide"></section>
    <section id="view-audit" class="pane hide"></section>
  </main>

<script>
let secret = '';
let unlocked = false;
let unlocking = false;
let totpCode = '';
let curTab = 'dashboard';
let lastClaimCount = 0;
let chartDays = 7;
let cachedSeries = [];
document.getElementById('sec').value = secret;

function setRange(days, el){
  chartDays = days;
  document.querySelectorAll('.chips .chip').forEach(c => c.classList.remove('on'));
  if(el) el.classList.add('on');
  renderChart(cachedSeries);
}

function renderChart(series){
  const svg = document.getElementById('revChart');
  const slice = (series||[]).slice(-chartDays);
  if(!slice.length){ svg.innerHTML = '<text x="300" y="95" text-anchor="middle" fill="#978e7f" font-size="13">No order history yet</text>'; return; }
  const maxV = Math.max(1, ...slice.map(x => x.orders || 0));
  const w = 560, h = 130, ox = 25, oy = 155;
  const pts = slice.map((d, i) => {
    const x = ox + (slice.length === 1 ? w/2 : (i * w / (slice.length - 1)));
    const y = oy - ((d.orders || 0) / maxV) * h;
    return { x, y, d };
  });
  const line = pts.map((p,i) => (i===0?'M':'L') + p.x.toFixed(1) + ',' + p.y.toFixed(1)).join(' ');
  const area = line + ' L' + pts[pts.length-1].x.toFixed(1) + ',' + oy + ' L' + pts[0].x.toFixed(1) + ',' + oy + ' Z';
  const dots = pts.map(p => '<circle cx="'+p.x.toFixed(1)+'" cy="'+p.y.toFixed(1)+'" r="3.5" fill="#d9f7fc" stroke="#4fd8eb" stroke-width="1.8"><title>'+p.d.date+': '+p.d.orders+' orders ($'+(p.d.revCents/100).toFixed(2)+')</title></circle>').join('');
  svg.innerHTML = '<defs><linearGradient id="gArea" x1="0" y1="0" x2="0" y2="1"><stop offset="0%" stop-color="#4fd8eb" stop-opacity="0.38"/><stop offset="100%" stop-color="#4fd8eb" stop-opacity="0"/></linearGradient></defs>'
    + '<g stroke="#14262c" stroke-width="1"><line x1="20" y1="25" x2="585" y2="25"/><line x1="20" y1="90" x2="585" y2="90"/><line x1="20" y1="155" x2="585" y2="155"/></g>'
    + '<text x="16" y="30" fill="#7f9aa2" font-size="10">'+maxV+'</text><text x="16" y="158" fill="#7f9aa2" font-size="10">0</text>'
    + '<path d="'+area+'" fill="url(#gArea)"/><path d="'+line+'" fill="none" stroke="#8ae8f5" stroke-width="2.5"/>' + dots
    + '<text x="25" y="176" fill="#7f9aa2" font-size="10">'+slice[0].date+'</text>'
    + '<text x="585" y="176" text-anchor="end" fill="#7f9aa2" font-size="10">'+slice[slice.length-1].date+'</text>';
}

const globeLatLon = {
  DE:[51.1,10.4], NL:[52.1,5.3], GB:[54.5,-2.5], UK:[54.5,-2.5], FR:[46.6,2.2],
  CH:[46.8,8.2], SE:[60.1,18.6], NO:[60.5,8.5], FI:[61.9,25.7], PL:[52.0,19.1],
  US:[39.8,-98.6], CA:[56.1,-106.3], BR:[-14.2,-51.9], MX:[23.6,-102.5],
  NG:[9.1,8.7], ZA:[-30.6,22.9], AE:[24.5,54.4], TR:[38.9,35.2],
  RU:[55.8,37.6], IN:[20.6,78.9], SG:[1.35,103.8], HK:[22.3,114.2],
  JP:[36.2,138.3], KR:[35.9,127.8], AU:[-25.3,133.8]
};
const globeLands = [
  // North America
  [[70,-162],[72,-125],[68,-90],[58,-64],[45,-62],[38,-75],[25,-81],[29,-95],[19,-96],[9,-79],[15,-87],[22,-105],[32,-117],[49,-125],[60,-140],[66,-168]],
  // Greenland
  [[82,-35],[78,-18],[65,-38],[60,-46],[72,-56],[81,-52]],
  // South America
  [[10,-75],[5,-52],[-5,-35],[-23,-43],[-35,-54],[-54,-68],[-42,-73],[-18,-71],[-2,-81]],
  // Europe
  [[71,28],[68,14],[60,5],[51,2],[43,-9],[36,-6],[43,3],[44,12],[38,16],[41,28],[46,31],[55,28],[60,29]],
  // UK & Ireland
  [[58,-5],[57,-2],[51,1],[50,-5],[54,-8]],
  // Africa
  [[35,-6],[36,10],[32,32],[12,44],[-2,41],[-18,36],[-34,18],[-20,12],[-4,9],[6,-5],[14,-17],[28,-13]],
  // Asia
  [[70,32],[74,78],[72,135],[66,170],[54,140],[42,132],[30,122],[22,114],[10,105],[1,103],[8,98],[22,90],[8,77],[25,66],[27,50],[12,44],[36,36],[46,31]],
  // Japan
  [[44,144],[38,141],[33,131],[36,136],[41,140]],
  // Australia
  [[-12,131],[-14,143],[-26,153],[-38,148],[-35,118],[-22,114]]
];
let globeNodes = [];
let globeRotLon = -12;
let globeRotLat = 34;
let globeDragging = false;
let globeLastX = 0, globeLastY = 0;
let globeStarted = false;
let globePoints = [];

function globeProj(lat, lon, r, cx, cy){
  const phi = lat * Math.PI / 180;
  const lam = (lon - globeRotLon) * Math.PI / 180;
  const p0 = globeRotLat * Math.PI / 180;
  const cosPhi = Math.cos(phi), sinPhi = Math.sin(phi);
  const cosLam = Math.cos(lam), sinLam = Math.sin(lam);
  const x = cx + r * cosPhi * sinLam;
  const y = cy - r * (Math.cos(p0) * sinPhi - Math.sin(p0) * cosPhi * cosLam);
  const z = Math.sin(p0) * sinPhi + Math.cos(p0) * cosPhi * cosLam;
  return { x, y, z };
}

function drawGlobe(){
  const cv = document.getElementById('globeCanvas');
  if(!cv) return;
  const rect = cv.getBoundingClientRect();
  const dpr = Math.min(window.devicePixelRatio || 1, 2);
  const w = Math.max(200, Math.round(rect.width || 380));
  const h = Math.max(160, Math.round(rect.height || 210));
  if(cv.width !== w * dpr || cv.height !== h * dpr){ cv.width = w * dpr; cv.height = h * dpr; }
  const ctx = cv.getContext('2d');
  ctx.setTransform(dpr, 0, 0, dpr, 0, 0);
  ctx.clearRect(0, 0, w, h);

  const cx = w / 2, cy = h / 2, r = Math.min(w, h) * 0.43;

  // Outer atmosphere glow
  const glow = ctx.createRadialGradient(cx, cy, r * 0.85, cx, cy, r * 1.18);
  glow.addColorStop(0, 'rgba(79,216,235,0.22)');
  glow.addColorStop(1, 'rgba(79,216,235,0)');
  ctx.fillStyle = glow;
  ctx.beginPath(); ctx.arc(cx, cy, r * 1.18, 0, Math.PI * 2); ctx.fill();

  // Ocean sphere
  const ocean = ctx.createRadialGradient(cx - r * 0.3, cy - r * 0.35, r * 0.1, cx, cy, r);
  ocean.addColorStop(0, '#0f2a33');
  ocean.addColorStop(0.65, '#09181e');
  ocean.addColorStop(1, '#040a0d');
  ctx.fillStyle = ocean;
  ctx.beginPath(); ctx.arc(cx, cy, r, 0, Math.PI * 2); ctx.fill();

  ctx.save();
  ctx.beginPath(); ctx.arc(cx, cy, r, 0, Math.PI * 2); ctx.clip();

  // Graticule lines
  ctx.strokeStyle = 'rgba(79,216,235,0.11)';
  ctx.lineWidth = 0.7;
  for(let lat = -60; lat <= 60; lat += 30){
    ctx.beginPath();
    let started = false;
    for(let lon = -180; lon <= 180; lon += 6){
      const p = globeProj(lat, lon, r, cx, cy);
      if(p.z > 0){ if(!started){ ctx.moveTo(p.x, p.y); started = true; } else ctx.lineTo(p.x, p.y); }
      else started = false;
    }
    ctx.stroke();
  }
  for(let lon = -180; lon < 180; lon += 30){
    ctx.beginPath();
    let started = false;
    for(let lat = -90; lat <= 90; lat += 6){
      const p = globeProj(lat, lon, r, cx, cy);
      if(p.z > 0){ if(!started){ ctx.moveTo(p.x, p.y); started = true; } else ctx.lineTo(p.x, p.y); }
      else started = false;
    }
    ctx.stroke();
  }

  // Continents
  ctx.fillStyle = 'rgba(20,56,66,0.92)';
  ctx.strokeStyle = 'rgba(79,216,235,0.42)';
  ctx.lineWidth = 0.85;
  globeLands.forEach(poly => {
    let anyFront = false;
    ctx.beginPath();
    let first = true;
    poly.forEach(([lat, lon]) => {
      const p = globeProj(lat, lon, r, cx, cy);
      if(p.z > -0.1) anyFront = true;
      if(first){ ctx.moveTo(p.x, p.y); first = false; } else ctx.lineTo(p.x, p.y);
    });
    ctx.closePath();
    if(anyFront){ ctx.fill(); ctx.stroke(); }
  });

  // Great-circle arcs between live nodes
  const projected = globeNodes.map((n, idx) => {
    const ll = globeLatLon[(n.countryCode || '').toUpperCase()] || [48 + (idx * 6) % 20, 8 + (idx * 14) % 40];
    return { n, lat: ll[0], lon: ll[1], p: globeProj(ll[0], ll[1], r, cx, cy) };
  });
  if(projected.length > 1){
    const a = projected[0];
    ctx.strokeStyle = 'rgba(79,216,235,0.75)';
    ctx.lineWidth = 1.4;
    for(let i = 1; i < projected.length; i++){
      const b = projected[i];
      ctx.beginPath();
      let started = false;
      for(let t = 0; t <= 24; t++){
        const f = t / 24;
        const lat = a.lat + (b.lat - a.lat) * f;
        const lon = a.lon + (b.lon - a.lon) * f;
        const lift = 1 + 0.14 * Math.sin(f * Math.PI);
        const pt = globeProj(lat, lon, r * lift, cx, cy);
        if(pt.z > -0.05){ if(!started){ ctx.moveTo(pt.x, pt.y); started = true; } else ctx.lineTo(pt.x, pt.y); }
        else started = false;
      }
      ctx.stroke();
    }
  }

  ctx.restore();

  // Sphere rim highlight
  ctx.strokeStyle = 'rgba(79,216,235,0.38)';
  ctx.lineWidth = 1.2;
  ctx.beginPath(); ctx.arc(cx, cy, r, 0, Math.PI * 2); ctx.stroke();

  // Live node markers
  const pulse = 0.5 + 0.5 * Math.sin(Date.now() / 360);
  globePoints = [];
  projected.forEach(({ n, p }) => {
    const front = p.z > 0;
    ctx.beginPath();
    ctx.arc(p.x, p.y, front ? (5.5 + pulse * 4) : 3, 0, Math.PI * 2);
    ctx.fillStyle = front ? 'rgba(79,216,235,' + (0.28 - pulse * 0.14).toFixed(2) + ')' : 'rgba(79,216,235,0.08)';
    ctx.fill();
    ctx.beginPath();
    ctx.arc(p.x, p.y, front ? 3.8 : 2.2, 0, Math.PI * 2);
    ctx.fillStyle = front ? '#8ae8f5' : 'rgba(138,232,245,0.32)';
    ctx.fill();
    if(front){
      ctx.strokeStyle = '#052830'; ctx.lineWidth = 1; ctx.stroke();
      globePoints.push({ x: p.x, y: p.y, label: (n.countryName || n.countryCode || 'Node') + (n.city ? ' · ' + n.city : '') });
    }
  });
}

function initGlobe(){
  if(globeStarted) return;
  const cv = document.getElementById('globeCanvas');
  const tip = document.getElementById('globeTip');
  if(!cv) return;
  globeStarted = true;
  cv.addEventListener('pointerdown', e => {
    globeDragging = true; globeLastX = e.clientX; globeLastY = e.clientY;
    cv.style.cursor = 'grabbing'; cv.setPointerCapture(e.pointerId);
  });
  cv.addEventListener('pointermove', e => {
    if(globeDragging){
      globeRotLon -= (e.clientX - globeLastX) * 0.45;
      globeRotLat = Math.max(-75, Math.min(75, globeRotLat + (e.clientY - globeLastY) * 0.35));
      globeLastX = e.clientX; globeLastY = e.clientY;
      if(tip) tip.classList.add('hide');
      return;
    }
    if(tip){
      const rect = cv.getBoundingClientRect();
      const mx = e.clientX - rect.left, my = e.clientY - rect.top;
      const hit = globePoints.find(pt => Math.hypot(pt.x - mx, pt.y - my) < 12);
      if(hit){ tip.textContent = hit.label; tip.style.left = hit.x + 'px'; tip.style.top = hit.y + 'px'; tip.classList.remove('hide'); }
      else tip.classList.add('hide');
    }
  });
  const endDrag = () => { globeDragging = false; cv.style.cursor = 'grab'; };
  cv.addEventListener('pointerup', endDrag);
  cv.addEventListener('pointercancel', endDrag);
  cv.addEventListener('pointerleave', () => { endDrag(); if(tip) tip.classList.add('hide'); });

  const tick = () => {
    if(!globeDragging) globeRotLon += 0.14;
    drawGlobe();
    requestAnimationFrame(tick);
  };
  requestAnimationFrame(tick);
}

function renderMap(nodes){
  globeNodes = nodes || [];
  const mb = document.getElementById('mapBadge');
  mb.textContent = globeNodes.length ? (globeNodes.length + ' Live') : '0 Nodes';
  mb.className = 'badge ' + (globeNodes.length ? 'b-ok' : 'b-mut');
  initGlobe();
  drawGlobe();
}
initGlobe();

function api(path, opts={}){
  const hdrs = { 'X-Admin-Secret': secret, 'Content-Type': 'application/json', ...(opts.headers||{}) };
  if(totpCode) hdrs['X-Admin-TOTP'] = totpCode;
  return fetch('/v2' + path, { ...opts, headers: hdrs });
}

function beep(){
  try{ const c=new (window.AudioContext||window.webkitAudioContext)(),o=c.createOscillator(); o.frequency.value=880; o.connect(c.destination); o.start(); setTimeout(()=>o.stop(),130); }catch(_){}
}

async function unlock(){
  if(unlocking) return;
  unlocked = false;
  secret = document.getElementById('sec').value.trim();
  const code = document.getElementById('totp').value.trim();
  totpCode = /^[0-9]{6}$/.test(code) ? code : '';
  if(!secret){ refreshCurrent(); return; }
  unlocking = true;
  const status = document.getElementById('lastSync');
  status.textContent = 'Checking credentials…';
  try {
    const response = await api('/admin/overview');
    if(!response.ok){
      secret = '';
      totpCode = '';
      const message = response.status === 401
        ? 'Credentials rejected (401). Check the Admin Secret. If you recently tried several times, wait 10 minutes before retrying.'
        : 'Console request failed ('+response.status+'). Try again.';
      status.textContent = message;
      if(curTab !== 'dashboard') showLocked(curTab, message);
      return;
    }
    unlocked = true;
    refreshCurrent();
  } catch (_) {
    secret = '';
    totpCode = '';
    status.textContent = 'Could not reach the console. Try again.';
  } finally {
    unlocking = false;
  }
}

function go(tab){
  curTab = tab;
  document.getElementById('sidebar').classList.remove('open');
  document.querySelectorAll('.pane').forEach(p => p.classList.add('hide'));
  document.getElementById('view-' + tab).classList.remove('hide');
  document.querySelectorAll('.nav button').forEach(b => b.classList.toggle('active', b.dataset.t === tab));
  refreshCurrent();
}

function showLocked(viewId, msg){
  const el = document.getElementById('view-' + viewId);
  if(!el) return;
  el.innerHTML = '<div class="card" style="max-width:460px">'
    + '<div class="card-h"><span>Console Locked</span><span class="badge b-warn">Auth Required</span></div>'
    + '<div class="subtitle" style="margin-bottom:12px">' + (msg || 'Enter your Admin Secret to load live data for this section.') + '</div>'
    + '<div style="display:flex;gap:8px;flex-wrap:wrap">'
    + '<input id="inlineSec" type="password" placeholder="Admin Secret" autocomplete="new-password" style="flex:1;min-width:180px" />'
    + '<button class="btn" onclick="secret=document.getElementById(\'inlineSec\').value.trim();document.getElementById(\'sec\').value=secret;unlock()">Unlock</button>'
    + '</div></div>';
}

function refreshCurrent(){
  if(!unlocked){
    document.getElementById('lastSync').textContent = 'Enter Admin Secret to unlock';
    if(curTab !== 'dashboard') showLocked(curTab);
    return;
  }
  loadOverview();
  if(curTab === 'payments') loadPayments();
  if(curTab === 'orders') loadOrders();
  if(curTab === 'customers') loadCustomers();
  if(curTab === 'nodes') loadNodes();
  if(curTab === 'codes') loadCodes();
  if(curTab === 'settings') loadSettings();
  if(curTab === 'audit') loadAudit();
}

async function loadOverview(){
  const [rOv, rCust] = await Promise.all([api('/admin/overview'), api('/admin/customers')]);
  if(!rOv.ok){
    if(rOv.status === 401){ unlocked = false; secret = ''; totpCode = ''; }
    document.getElementById('lastSync').textContent = 'Locked ('+rOv.status+')';
    return;
  }
  const ov = await rOv.json();
  document.getElementById('kUsers').textContent = ov.totalUsers;
  document.getElementById('kActive').textContent = ov.activeUsers + ' active';
  document.getElementById('kClaims').textContent = ov.pendingClaims;
  document.getElementById('kNodes').textContent = ov.totalNodes;
  document.getElementById('kRev').textContent = '$' + (ov.revenueUsdCents/100).toFixed(2);
  document.getElementById('bellCount').textContent = ov.pendingClaims;
  document.getElementById('navBadge').textContent = ov.pendingClaims ? ' ('+ov.pendingClaims+')' : '';
  document.title = ov.pendingClaims ? '('+ov.pendingClaims+') NEVERDARK Console' : 'NEVERDARK · Owner Console';
  if(ov.pendingClaims > lastClaimCount) beep();
  lastClaimCount = ov.pendingClaims;
  document.getElementById('lastSync').textContent = 'Updated: ' + new Date().toISOString().slice(11,19) + ' UTC';
  window._lastAudit = ov.audit || [];
  cachedSeries = ov.dailySeries || [];
  renderChart(cachedSeries);
  renderMap(ov.nodes || []);

  if(rCust.ok){
    const cd = await rCust.json();
    const rows = (cd.customers||[]).slice(0,5).map(u => {
      const act = u.daysRemaining > 0;
      return '<tr><td><span class="avatar">'+u.last4.slice(0,2)+'</span><code>...'+u.last4+'</code></td>'
        +'<td><span class="badge b-mut">'+(u.planCode||'TRIAL')+'</span></td>'
        +'<td><span class="badge '+(act?'b-ok':'b-mut')+'">'+(act?'● Active':'● Expired')+'</span></td>'
        +'<td>'+u.daysRemaining+'d</td></tr>';
    }).join('');
    document.getElementById('recentUsersBody').innerHTML = rows || '<tr><td colspan="4" class="subtitle">No users yet</td></tr>';
  }
}

function esc(s){ return String(s==null?'':s).replace(/&/g,'&amp;').replace(/</g,'&lt;').replace(/>/g,'&gt;').replace(/"/g,'&quot;').replace(/'/g,'&#39;'); }

async function loadPayments(){
  const [rC, rU, rS] = await Promise.all([api('/admin/claims'), api('/admin/unmatched'), api('/admin/summary')]);
  if(!rC.ok){ showLocked('payments', 'Locked ('+rC.status+'). Check your Admin Secret.'); return; }
  const cd = await rC.json(), ud = await rU.json(), sd = await rS.json();
  const claimList = Array.isArray(cd) ? cd : (cd.claims||[]);
  const unmList = Array.isArray(ud) ? ud : (ud.unmatched||[]);
  const claims = claimList.map(c => {
    const o = c.order || c;
    const flags = [
      c.lateClaim ? '<span class="badge b-bad">LATE</span>' : '',
      c.ambiguous ? '<span class="badge b-bad">AMBIGUOUS</span>' : '',
      c.linkedUnmatchedId ? '<span class="badge b-ok">MATCHED</span>' : ''
    ].join('');
    return '<div class="claim-card"><div style="display:flex;justify-content:space-between;flex-wrap:wrap;gap:8px">'
      +'<div><b>'+esc(o.code)+'</b> · '+esc(o.plan)+' · '+esc((o.way||'').toUpperCase())+' '+flags+'</div>'
      +'<div style="font-size:18px;font-weight:800;color:var(--gold2)">'+esc(c.amount||o.amount)+' '+esc(o.currency)+'</div></div>'
      +'<div class="subtitle">Note: <code>'+esc(c.claimNote||'—')+'</code></div>'
      +'<div class="look">'+esc(c.whatToLook||'')+'</div>'
      +'<div style="display:flex;gap:8px;flex-wrap:wrap">'
      +'<button class="btn" onclick="confirmOrder(\''+esc(o.id)+'\',\''+esc(o.code)+'\','+Number(o.totalMinor||o.amountMinor||0)+')">Confirm</button>'
      +'<button class="btn sec" onclick="partialOrder(\''+esc(o.id)+'\',\''+esc(o.code)+'\')">Confirm Partial</button>'
      +'<button class="btn bad" onclick="rejectOrder(\''+esc(o.id)+'\',\''+esc(o.code)+'\')">Reject</button>'
      +'</div></div>';
  }).join('');

  const unm = unmList.map(u => '<div class="claim-card" style="display:flex;justify-content:space-between"><div><b>'+esc((u.way||'').toUpperCase())+'</b> · '+esc(u.amountMinor)+' · <code>'+esc(u.reference)+'</code></div>'+(u.matchedOrderID?'<span class="badge b-ok">Matched</span>':'<span class="badge b-warn">Unmatched</span>')+'</div>').join('');
  document.getElementById('view-payments').innerHTML =
    '<div class="card" style="margin-bottom:14px"><div class="card-h"><span>Pending Claims ('+claimList.length+')</span><button class="btn sec" onclick="dlCsv()">Download Ledger CSV</button></div>'
    +(claims || '<div class="subtitle">No pending claims right now.</div>')+'</div>'
    +'<div class="card"><div class="card-h"><span>Unmatched Payments Inbox · Summary ('+esc(sd.date||'')+')</span></div>'
    +'<div style="display:flex;gap:8px;flex-wrap:wrap;margin-bottom:10px">'
    +'<select id="uWay"><option value="usdt">USDT</option><option value="sbp">SBP</option><option value="ngn">NGN</option></select>'
    +'<input id="uAmt" type="number" placeholder="Minor units" /><input id="uRef" placeholder="Reference / time" />'
    +'<button class="btn" onclick="addUnm()">Add Payment</button></div><div id="uCand"></div>'+unm+'</div>';
}

async function confirmOrder(id, code, totalMinor){
  if(!confirm('Confirm '+code+'?')) return;
  const r = await api('/admin/orders/'+encodeURIComponent(id)+'/confirm', {method:'POST', body:JSON.stringify({receivedMinor:Number(totalMinor||0)})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Confirm failed: '+r.status)); return; }
  refreshCurrent();
}
async function partialOrder(id, code){
  const raw = prompt('Received minor units for '+code+':'); if(!raw) return;
  const credit = confirm('Credit proportional days now?');
  const r = await api('/admin/orders/'+encodeURIComponent(id)+'/confirm-partial', {method:'POST', body:JSON.stringify({receivedMinor:Number(raw), creditDays:credit})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Partial confirm failed: '+r.status)); return; }
  refreshCurrent();
}
async function rejectOrder(id, code){
  const reason = prompt('Reject reason for '+code+':', 'Not found'); if(!reason) return;
  const r = await api('/admin/orders/'+encodeURIComponent(id)+'/reject', {method:'POST', body:JSON.stringify({reason})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Reject failed: '+r.status)); return; }
  refreshCurrent();
}
async function addUnm(){
  const r = await api('/admin/unmatched',{method:'POST',body:JSON.stringify({way:document.getElementById('uWay').value, amountMinor:Number(document.getElementById('uAmt').value), reference:document.getElementById('uRef').value})});
  const d = await r.json().catch(()=>({}));
  if(!r.ok){ alert(d.message||d.error||('Add failed: '+r.status)); return; }
  const uid = (d.unmatched && d.unmatched.id) || (d.payment && d.payment.id) || '';
  document.getElementById('uCand').innerHTML = (d.candidates||[]).map(o=>'<button class="btn" onclick="matchUnm(\''+esc(uid)+'\',\''+esc(o.id)+'\')">Match &amp; Confirm '+esc(o.code)+'</button>').join(' ') || '<span class="subtitle">Saved.</span>';
}
async function matchUnm(uid, oid){
  const r = await api('/admin/unmatched/'+encodeURIComponent(uid)+'/match',{method:'POST',body:JSON.stringify({orderId:oid})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Match failed: '+r.status)); return; }
  loadPayments();
}
async function dlCsv(){ const r=await api('/admin/ledger.csv'); const a=document.createElement('a'); a.href=URL.createObjectURL(new Blob([await r.text()],{type:'text/csv'})); a.download='neverdark-ledger.csv'; a.click(); }

async function loadOrders(){
  const r = await api('/admin/orders'); if(!r.ok){ showLocked('orders', 'Locked ('+r.status+').'); return; } const d = await r.json();
  const rows = (d.orders||[]).map(o => '<tr><td><b>'+esc(o.code)+'</b></td><td><code>...'+esc(o.accountLast4)+'</code></td><td>'+esc(o.plan)+' · '+esc(o.way)+'</td><td><b>'+esc(o.amount)+' '+esc(o.currency)+'</b></td><td><span class="badge b-mut">'+esc(o.status)+'</span></td><td>'
    +(o.status==='expired'||o.status==='rejected'?'<button class="btn" onclick="confirmOrder(\''+esc(o.id)+'\',\''+esc(o.code)+'\','+Number(o.totalMinor||0)+')">Confirm Late</button> ':'')
    +(o.status==='active'?'<button class="btn bad" onclick="refundOrder(\''+esc(o.id)+'\',\''+esc(o.code)+'\')">Refund</button> <button class="btn sec" onclick="refundReviewOrder(\''+esc(o.id)+'\',\''+esc(o.code)+'\')">Refund Review</button>':'')+'</td></tr>').join('');
  document.getElementById('view-orders').innerHTML = '<div class="card"><div class="card-h"><span>All Subscriptions &amp; Orders</span></div><table><thead><tr><th>Code</th><th>User</th><th>Plan</th><th>Amount</th><th>Status</th><th>Action</th></tr></thead><tbody>'+rows+'</tbody></table></div>';
}
async function refundOrder(id, code){
  const reason=prompt('Refund reason for '+code+':','Refund'); if(!reason)return;
  const r = await api('/admin/orders/'+encodeURIComponent(id)+'/refund',{method:'POST',body:JSON.stringify({reason})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Refund failed: '+r.status)); return; }
  loadOrders();
}
async function refundReviewOrder(id, code){
  const reason=prompt('Refund review reason for '+code+':','Owner review'); if(!reason)return;
  const extRef=prompt('External refund reference (leave blank if money NOT returned yet):','');
  const confirmed = extRef ? confirm('Confirm external refund '+extRef+' was ALREADY sent back to the customer (preserving current entitlement)?') : false;
  const r = await api('/admin/orders/'+encodeURIComponent(id)+'/refund-review',{method:'POST',body:JSON.stringify({reason, externalRef:extRef||'', decision:'preserve_entitlement', externalConfirmed:confirmed})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Refund review failed: '+r.status)); return; }
  loadOrders();
}

async function loadCustomers(){
  const q = document.getElementById('custQ')?.value || '';
  const r = await api('/admin/customers?q='+encodeURIComponent(q)); if(!r.ok){ showLocked('customers', 'Locked ('+r.status+').'); return; } const d = await r.json();
  const rows = (d.customers||[]).map(u => '<tr><td><code>...'+esc(u.last4)+'</code></td><td>'+esc(u.planCode)+'</td><td>'+esc(u.revoked?'Revoked':(u.daysRemaining>0?'Active':'Expired'))+'</td><td>'+esc(u.daysRemaining)+'d</td><td>'+esc(u.devicesCount)+'/'+esc(u.deviceAllowance||1)+'</td><td style="display:flex;gap:6px;flex-wrap:wrap"><button class="btn sec" onclick="openCust(\''+esc(u.last4)+'\')">Open</button><button class="btn sec" onclick="quickAdj(\''+esc(u.last4)+'\',7)">+7d</button><button class="btn sec" onclick="quickAdj(\''+esc(u.last4)+'\',-7)">-7d</button><button class="btn sec" onclick="adjDays(\''+esc(u.last4)+'\')">+/- Days</button><button class="btn bad" onclick="resetDev(\''+esc(u.last4)+'\')">Reset Devices</button>'+(u.revoked?'<button class="btn" onclick="restoreCust(\''+esc(u.last4)+'\')">Restore</button>':'<button class="btn bad" onclick="revokeCust(\''+esc(u.last4)+'\')">Revoke Key</button>')+'</td></tr>').join('');
  document.getElementById('view-customers').innerHTML = '<div class="card"><div class="card-h"><span>Users</span><div style="display:flex;gap:6px"><input id="custQ" value="'+esc(q)+'" placeholder="Last 4 of key"/><button class="btn" onclick="loadCustomers()">Search</button></div></div><table><thead><tr><th>Key</th><th>Plan</th><th>Status</th><th>Days</th><th>Devices</th><th>Actions</th></tr></thead><tbody>'+rows+'</tbody></table></div><div id="custDetail"></div>';
}
async function openCust(l4){
  const r = await api('/admin/customers/'+encodeURIComponent(l4));
  const d = await r.json().catch(()=>({}));
  if(!r.ok){ alert(d.message||d.error||('Load failed: '+r.status)); return; }
  const evs = (d.entitlementEvents||[]).slice(-15).reverse().map(e => '<tr><td>'+esc((e.at||'').slice(0,19).replace('T',' '))+'</td><td>'+esc(e.kind)+'</td><td>'+esc(e.daysDelta||0)+'</td><td>'+esc(e.actor)+'</td><td>'+esc(e.reason||'')+'</td></tr>').join('');
  document.getElementById('custDetail').innerHTML = '<div class="card" style="margin-top:12px"><div class="card-h"><span>Account ...'+esc(d.last4)+' · '+esc(d.planCode)+' ('+esc(d.devicesCount)+'/'+esc(d.deviceAllowance)+')</span></div><div class="subtitle">Status: '+esc(d.status)+' · Expires: '+esc(d.expiresAt)+' · Trial claimed: '+esc(d.trialClaimed)+'</div><table style="margin-top:8px"><thead><tr><th>Time</th><th>Kind</th><th>Days</th><th>Actor</th><th>Reason</th></tr></thead><tbody>'+(evs||'<tr><td colspan="5" class="subtitle">No events yet.</td></tr>')+'</tbody></table></div>';
}
async function quickAdj(l4, days){
  const reason = prompt('Reason for '+(days>0?'+':'')+days+'d on ...'+l4+':', 'Owner adjustment'); if(!reason) return;
  const r = await api('/admin/customers/'+encodeURIComponent(l4)+'/adjust',{method:'POST',body:JSON.stringify({days:Number(days),reason})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Adjustment failed: '+r.status)); return; }
  loadCustomers();
}
async function adjDays(l4){
  const d=prompt('Days (+/-) for ...'+l4+':','30'); if(!d)return;
  const reason=prompt('Reason:','Support'); if(!reason)return;
  const r = await api('/admin/customers/'+encodeURIComponent(l4)+'/adjust',{method:'POST',body:JSON.stringify({days:Number(d),reason})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Adjustment failed: '+r.status)); return; }
  loadCustomers();
}
async function resetDev(l4){
  if(!confirm('Reset devices for ...'+l4+'?'))return;
  const r = await api('/admin/customers/'+encodeURIComponent(l4)+'/reset-devices',{method:'POST',body:'{}'});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Reset failed: '+r.status)); return; }
  loadCustomers();
}
async function revokeCust(l4){
  const c = prompt('Type '+l4+' to revoke this key:',''); if(c!==l4) return;
  const r = await api('/admin/customers/'+encodeURIComponent(l4)+'/revoke',{method:'POST',body:JSON.stringify({confirm:c})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Revoke failed: '+r.status)); return; }
  loadCustomers();
}
async function restoreCust(l4){
  const reason = prompt('Reason to restore ...'+l4+':','Owner review cleared'); if(!reason) return;
  const r = await api('/admin/customers/'+encodeURIComponent(l4)+'/restore',{method:'POST',body:JSON.stringify({reason})});
  if(!r.ok){ const e=await r.json().catch(()=>({})); alert(e.message||e.error||('Restore failed: '+r.status)); return; }
  loadCustomers();
}

async function loadNodes(){
  const [r, rTel] = await Promise.all([api('/admin/nodes'), fetch('/v1/admin/telemetry', {headers:{'X-Admin-Secret': secret}})]);
  if(!r.ok){ showLocked('nodes', 'Locked ('+r.status+').'); return; }
  const d = await r.json();
  let telHtml = '';
  if(rTel.ok){
    const t = await rTel.json();
    const rxMb = ((t.totalRxBytes||0)/(1024*1024)).toFixed(2);
    const txMb = ((t.totalTxBytes||0)/(1024*1024)).toFixed(2);
    const evRows = (t.recentEvents||[]).slice(-10).reverse().map(e => '<tr><td>'+new Date(e.ts).toISOString().slice(11,19)+'</td><td>'+e.country+'</td><td><code>'+e.rung+'</code></td><td>'+e.state+'</td><td>'+e.rtt+'ms</td><td>'+(e.error_code||'—')+'</td></tr>').join('');
    telHtml = '<div class="card" style="margin-bottom:14px"><div class="card-h"><span>Live Sessions, Bandwidth &amp; Telemetry</span><span class="badge b-ok">Active Sessions: '+(t.activeSessions||0)+' · Rx '+rxMb+' MB / Tx '+txMb+' MB</span></div><table><thead><tr><th>Time</th><th>Country</th><th>Rung</th><th>State</th><th>RTT</th><th>Code</th></tr></thead><tbody>'+(evRows||'<tr><td colspan="6" class="subtitle">No telemetry events yet.</td></tr>')+'</tbody></table></div>';
  }
  document.getElementById('view-nodes').innerHTML = telHtml + '<div class="card"><div class="card-h"><span>VPN Exit Nodes (vless://, trojan://, ss://)</span><button class="btn" onclick="saveNodes()">Save Nodes</button></div><textarea id="nodesJson" style="width:100%;height:300px;font-family:monospace">'+JSON.stringify(d.nodes||[],null,2)+'</textarea></div>';
}
async function saveNodes(){ try{ const nodes=JSON.parse(document.getElementById('nodesJson').value); const r=await api('/admin/nodes',{method:'POST',body:JSON.stringify({nodes})}); if(r.ok) alert('Nodes updated!'); }catch(e){ alert('Invalid JSON: '+e); } }

async function loadCodes(){
  const r = await api('/admin/codes'); if(!r.ok){ showLocked('codes', 'Locked ('+r.status+').'); return; } const d = await r.json();
  const rows = (d.codes||[]).map(c => '<tr><td><code>'+c.id+'</code></td><td>'+c.kind+'</td><td>'+c.days+'d</td><td>'+(c.voidedAt?'<span class="badge b-bad">VOID</span>':(c.usedAt?'<span class="badge b-mut">USED (...'+c.usedLast4+')</span>':'<span class="badge b-ok">ACTIVE</span>'))+'</td><td>'+(!c.usedAt&&!c.voidedAt?'<button class="btn bad" onclick="voidCode(\''+c.id+'\')">Void</button>':'')+'</td></tr>').join('');
  document.getElementById('view-codes').innerHTML = '<div class="card" style="margin-bottom:14px"><div class="card-h"><span>Create Trial / Gift / Reseller Codes</span></div><div style="display:flex;gap:8px;flex-wrap:wrap"><select id="cKind"><option value="trial">Trial (3d)</option><option value="gift">Gift (30d)</option><option value="reseller">Reseller</option></select><input id="cDays" type="number" value="3" style="width:80px"/><input id="cCnt" type="number" value="1" style="width:80px"/><button class="btn" onclick="genCodes()">Generate</button></div><pre id="newCodes" style="color:var(--ok);margin:8px 0 0;white-space:pre-wrap"></pre></div><div class="card"><table><thead><tr><th>ID</th><th>Kind</th><th>Days</th><th>Status</th><th>Action</th></tr></thead><tbody>'+rows+'</tbody></table></div>';
}
async function genCodes(){ const r=await api('/admin/codes',{method:'POST',body:JSON.stringify({kind:document.getElementById('cKind').value,days:Number(document.getElementById('cDays').value),count:Number(document.getElementById('cCnt').value)})}); const d=await r.json(); await loadCodes(); document.getElementById('newCodes').textContent='COPY NOW (shown once):\n'+(d.codes||[]).join('\n'); }
async function voidCode(id){ await api('/admin/codes/'+id+'/void',{method:'POST',body:'{}'}); loadCodes(); }

async function loadSettings(){
  const r = await api('/admin/settings'); if(!r.ok){ showLocked('settings', 'Locked ('+r.status+').'); return; } const s = await r.json();
  document.getElementById('view-settings').innerHTML = '<div class="card"><div class="card-h"><span>Payment Details, Prices &amp; Caps</span><button class="btn" onclick="saveSettings()">Save &amp; Apply Now</button></div><textarea id="setJson" style="width:100%;height:360px;font-family:monospace">'+JSON.stringify(s,null,2)+'</textarea></div>';
}
async function saveSettings(){ try{ const obj=JSON.parse(document.getElementById('setJson').value); const r=await api('/admin/settings',{method:'PUT',body:JSON.stringify(obj)}); if(!r.ok){ const e=await r.json(); alert(e.message||e.error); return; } alert('Settings applied!'); }catch(e){ alert('Invalid JSON: '+e); } }

function loadAudit(){
  if(!secret){ showLocked('audit'); return; }
  const rows = (window._lastAudit||[]).map(a => '<tr><td>'+new Date(a.at).toISOString().slice(0,19).replace('T',' ')+'</td><td><b>'+a.actor+'</b></td><td>'+a.action+'</td><td><code>'+a.target+'</code></td><td>'+a.detail+'</td></tr>').join('');
  document.getElementById('view-audit').innerHTML = '<div class="card"><div class="card-h"><span>Audit Logs</span></div><table><thead><tr><th>Time</th><th>Actor</th><th>Action</th><th>Target</th><th>Detail</th></tr></thead><tbody>'+(rows||'<tr><td colspan="5" class="subtitle">No audit entries yet.</td></tr>')+'</tbody></table></div>';
}

setInterval(() => { if(unlocked && !unlocking) loadOverview(); }, 10000);
</script>
</body>
</html>`
