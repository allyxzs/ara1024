package main

import (
	"encoding/json"
	"strings"
)

func paginaHTML() string {
	d, _ := json.Marshal(dicts)
	return strings.Replace(paginaTemplate, "__DICTS__", string(d), 1)
}

const paginaTemplate = `<!DOCTYPE html>
<html lang="en">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 1024 — Air Quality Lab</title>
<style>
:root{--bg:#050b16;--panel:rgba(13,27,48,.72);--line:rgba(56,189,248,.22);--txt:#e6f2ff;--mut:#8fb3d9;--acc:#38bdf8;--acc2:#2563eb;--warn:#fbbf24;--bad:#f87171}
*{box-sizing:border-box}
body{margin:0;font-family:system-ui,-apple-system,"Segoe UI",sans-serif;color:var(--txt);
background:radial-gradient(900px 500px at 85% -10%,rgba(37,99,235,.35),transparent 60%),
radial-gradient(700px 420px at -10% 110%,rgba(56,189,248,.18),transparent 60%),var(--bg);min-height:100vh}
.wrap{max-width:1120px;margin:0 auto;padding:20px 16px 40px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:flex-start;justify-content:space-between}
h1{font-size:clamp(24px,4vw,38px);margin:0;letter-spacing:.2px}
h1 .n{color:var(--acc)}
.tag{color:var(--mut);max-width:620px;margin:6px 0 0;line-height:1.45}
.lang{display:flex;gap:6px;flex-wrap:wrap}
.lang button,.pill{background:var(--panel);border:1px solid var(--line);color:var(--mut);border-radius:999px;
padding:7px 14px;cursor:pointer;font:inherit;font-size:14px;backdrop-filter:blur(8px)}
.lang button.on{background:linear-gradient(135deg,var(--acc2),var(--acc));color:#fff;border-color:transparent;font-weight:700}
.grid{display:grid;grid-template-columns:minmax(0,1.55fr) minmax(280px,1fr);gap:16px;margin-top:18px}
@media(max-width:820px){.grid{grid-template-columns:minmax(0,1fr)}}
.card{background:var(--panel);border:1px solid var(--line);border-radius:20px;padding:18px;backdrop-filter:blur(10px);
box-shadow:0 18px 44px rgba(0,0,0,.45)}
.heroTop{display:flex;flex-wrap:wrap;gap:18px;align-items:center;justify-content:space-between}
.aqiBig{font-size:clamp(64px,10vw,104px);font-weight:800;line-height:.95;
background:linear-gradient(120deg,#7dd3fc,var(--acc) 45%,var(--acc2));-webkit-background-clip:text;background-clip:text;color:transparent}
.aqiLab{color:var(--mut);font-size:13px;text-transform:uppercase;letter-spacing:.14em}
.cat{display:inline-block;margin-top:8px;padding:6px 14px;border-radius:999px;font-weight:700;font-size:14px;
border:1px solid var(--line);background:rgba(56,189,248,.12)}
.stats{display:grid;grid-template-columns:repeat(auto-fit,minmax(130px,1fr));gap:10px;margin-top:16px}
.stat{background:rgba(5,11,22,.55);border:1px solid var(--line);border-radius:14px;padding:12px}
.stat b{display:block;font-size:24px}
.stat span{color:var(--mut);font-size:12.5px;line-height:1.3;display:block;margin-top:2px}
canvas{width:100%;height:250px;display:block;margin-top:10px}
h2{font-size:16px;margin:0 0 12px;color:#cfe8ff}
.ctl{margin:14px 0}
.ctl label{display:flex;flex-wrap:wrap;justify-content:space-between;gap:8px;color:var(--mut);font-size:14px;margin-bottom:6px}
.ctl label b{color:var(--txt)}
input[type=range]{width:100%;accent-color:var(--acc)}
.row{display:flex;flex-wrap:wrap;gap:8px;margin-top:14px}
.btn{background:linear-gradient(135deg,var(--acc2),var(--acc));color:#fff;border:0;border-radius:999px;
padding:10px 18px;font:inherit;font-weight:700;cursor:pointer}
.btn.ghost{background:transparent;border:1px solid var(--line);color:var(--txt)}
.pill:hover,.lang button:hover{color:var(--txt)}
.switch{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;margin:14px 0;color:var(--mut);font-size:14px}
.switch input{width:20px;height:20px;accent-color:var(--acc)}
.delta{margin-top:14px;border-top:1px dashed var(--line);padding-top:12px;display:none}
.delta b{font-size:20px}
p.body{color:var(--mut);line-height:1.55;margin:0}
footer{color:var(--mut);font-size:13px;margin-top:18px;text-align:center}
.err{color:var(--bad);min-height:20px;margin-top:8px;font-size:14px}
</style>
</head>
<body>
<div class="wrap">
<header>
<div>
<h1><span class="n">ARA 1024</span> · <span data-i18n="title2"></span></h1>
<p class="tag" data-i18n="tagline"></p>
</div>
<nav class="lang" aria-label="Language">
<button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button>
</nav>
</header>

<div class="grid">
<section class="card">
<div class="heroTop">
<div>
<div class="aqiLab" data-i18n="aqi24"></div>
<div class="aqiBig" id="aqi">–</div>
<span class="cat" id="cat">–</span>
</div>
<div class="stats" style="flex:1;min-width:min(320px,100%)">
<div class="stat"><b id="mean">–</b><span data-i18n="mean"></span></div>
<div class="stat"><b id="peak">–</b><span data-i18n="peak"></span></div>
<div class="stat"><b id="hoursAbove">–</b><span data-i18n="hoursAbove"></span></div>
</div>
</div>
<h2 style="margin-top:20px" data-i18n="curveTitle"></h2>
<canvas id="curve" width="900" height="380"></canvas>
<div class="delta" id="deltaBox">
<div><span data-i18n="baseline"></span> → <span data-i18n="current"></span></div>
<div style="margin-top:6px"><span data-i18n="deltaMean"></span>: <b id="deltaMean">–</b>
&nbsp;·&nbsp; <span data-i18n="deltaAqi"></span>: <b id="deltaAqi">–</b></div>
</div>
<div class="err" id="err"></div>
</section>

<aside class="card">
<h2 data-i18n="presets"></h2>
<div class="row" style="margin-top:0">
<button class="pill" data-preset="rush" data-i18n="presetRush"></button>
<button class="pill" data-preset="rain" data-i18n="presetRain"></button>
<button class="pill" data-preset="inversion" data-i18n="presetInversion"></button>
<button class="pill" data-preset="clean" data-i18n="presetClean"></button>
</div>
<div class="ctl"><label><span data-i18n="traffic"></span><b id="v-traffic"></b></label>
<input type="range" id="traffic" min="0" max="100" value="70"></div>
<div class="ctl"><label><span data-i18n="industry"></span><b id="v-industry"></b></label>
<input type="range" id="industry" min="0" max="100" value="45"></div>
<div class="ctl"><label><span data-i18n="biomass"></span><b id="v-biomass"></b></label>
<input type="range" id="biomass" min="0" max="100" value="55"></div>
<div class="ctl"><label><span data-i18n="wind"></span><b id="v-wind"></b></label>
<input type="range" id="wind" min="0" max="60" value="6"></div>
<div class="ctl"><label><span data-i18n="rain"></span><b id="v-rain"></b></label>
<input type="range" id="rain" min="0" max="60" value="0"></div>
<div class="switch"><span data-i18n="inversion"></span>
<span><b id="v-inversion"></b> <input type="checkbox" id="inversion" checked></span></div>
<div class="row">
<button class="btn" id="simulate" data-i18n="simulate"></button>
<button class="btn ghost" id="pin" data-i18n="setBaseline"></button>
<button class="btn ghost" id="unpin" data-i18n="clearBaseline" style="display:none"></button>
</div>
</aside>
</div>

<div class="grid">
<section class="card"><h2 data-i18n="howTitle"></h2><p class="body" data-i18n="howBody"></p></section>
<section class="card"><h2 data-i18n="honestTitle"></h2><p class="body" data-i18n="honestBody"></p></section>
</div>
<footer data-i18n="local"></footer>
</div>
<script>
const DICTS = __DICTS__;
const PRESETS = {
  rush:{traffic:90,industry:55,biomass:30,wind:10,rain:0,inversion:false},
  rain:{traffic:60,industry:45,biomass:25,wind:28,rain:22,inversion:false},
  inversion:{traffic:70,industry:45,biomass:55,wind:6,rain:0,inversion:true},
  clean:{traffic:22,industry:18,biomass:8,wind:24,rain:4,inversion:false}
};
let lang = localStorage.getItem("ara1024-lang") || "en";
if(!DICTS[lang]) lang = "en";
let last = null, baseline = null;
const $ = id => document.getElementById(id);
const t = k => (DICTS[lang] && DICTS[lang][k]) || DICTS.en[k] || k;

function applyLang(){
  document.documentElement.lang = lang === "pt" ? "pt-BR" : lang;
  document.title = t("title");
  document.querySelectorAll("[data-i18n]").forEach(el=>{
    const k = el.dataset.i18n;
    el.textContent = k === "title2" ? t("title").replace(/^ARA 1024 — /,"") : t(k);
  });
  document.querySelectorAll(".lang button").forEach(b=>b.classList.toggle("on", b.dataset.lang===lang));
  syncLabels();
  if(last) render(last);
}
function scenario(){
  return {name:"ui", traffic:+$("traffic").value, industry:+$("industry").value,
    biomass:+$("biomass").value, wind_kmh:+$("wind").value, rain_mm:+$("rain").value,
    inversion:$("inversion").checked};
}
function syncLabels(){
  ["traffic","industry","biomass","wind","rain"].forEach(k=>$("v-"+k).textContent = $(k).value);
  $("v-inversion").textContent = $("inversion").checked ? t("on") : t("off");
}
async function simulate(){
  syncLabels(); $("err").textContent = "";
  try{
    const r = await fetch("/api/simulate",{method:"POST",headers:{"Content-Type":"application/json"},
      body:JSON.stringify(scenario())});
    if(!r.ok) throw new Error((await r.json()).error || r.status);
    last = await r.json(); render(last);
  }catch(e){ $("err").textContent = t("error") + ": " + e.message; }
}
function render(res){
  $("aqi").textContent = res.aqi_24h;
  $("cat").textContent = t("cat_"+res.category);
  $("mean").textContent = res.mean_pm25_ug_m3.toFixed(1) + " µg/m³";
  $("peak").textContent = res.peak_pm25_ug_m3.toFixed(1) + " µg/m³ " + t("atHour") + " " + res.peak_hour + "h";
  $("hoursAbove").textContent = res.hours_above_35_4 + " / 24";
  drawCurve(res);
  if(baseline){
    const dm = (res.mean_pm25_ug_m3-baseline.mean_pm25_ug_m3)/baseline.mean_pm25_ug_m3*100;
    $("deltaMean").textContent = (dm>0?"+":"") + dm.toFixed(1) + "%";
    const da = res.aqi_24h - baseline.aqi_24h;
    $("deltaAqi").textContent = (da>0?"+":"") + da;
    $("deltaBox").style.display = "block";
  } else $("deltaBox").style.display = "none";
}
function drawCurve(res){
  const c = $("curve"), ctx = c.getContext("2d"), W=c.width, H=c.height;
  const padL=56, padR=18, padT=26, padB=40;
  const all = res.hours.map(h=>h.pm25_ug_m3).concat(baseline?baseline.hours.map(h=>h.pm25_ug_m3):[]);
  const maxY = Math.max(60, Math.ceil(Math.max(...all)/20)*20);
  const X = h => padL + (W-padL-padR)*h/23, Y = v => H-padB-(H-padT-padB)*v/maxY;
  ctx.clearRect(0,0,W,H);
  ctx.strokeStyle="rgba(143,179,217,.25)"; ctx.fillStyle="#8fb3d9"; ctx.font="20px system-ui";
  for(let v=0; v<=maxY; v+=20){ ctx.beginPath(); ctx.moveTo(padL,Y(v)); ctx.lineTo(W-padR,Y(v)); ctx.stroke();
    ctx.fillText(String(v), 8, Y(v)+6); }
  for(let h=0; h<24; h+=4) ctx.fillText(h+"h", X(h)-12, H-12);
  // 35.4 threshold
  ctx.strokeStyle="#fbbf24"; ctx.setLineDash([8,7]); ctx.beginPath();
  ctx.moveTo(padL,Y(35.4)); ctx.lineTo(W-padR,Y(35.4)); ctx.stroke(); ctx.setLineDash([]);
  ctx.fillStyle="#fbbf24"; ctx.fillText(t("threshold"), padL+8, Y(35.4)-10);
  const line=(hours,color,width,fill)=>{
    ctx.beginPath();
    hours.forEach((p,i)=> i?ctx.lineTo(X(p.hour),Y(p.pm25_ug_m3)):ctx.moveTo(X(p.hour),Y(p.pm25_ug_m3)));
    if(fill){ ctx.save(); ctx.lineTo(X(23),Y(0)); ctx.lineTo(X(0),Y(0)); ctx.closePath();
      const g=ctx.createLinearGradient(0,padT,0,H-padB);
      g.addColorStop(0,"rgba(56,189,248,.45)"); g.addColorStop(1,"rgba(37,99,235,.03)");
      ctx.fillStyle=g; ctx.fill(); ctx.restore(); ctx.beginPath();
      hours.forEach((p,i)=> i?ctx.lineTo(X(p.hour),Y(p.pm25_ug_m3)):ctx.moveTo(X(p.hour),Y(p.pm25_ug_m3))); }
    ctx.strokeStyle=color; ctx.lineWidth=width; ctx.lineJoin="round"; ctx.stroke(); ctx.lineWidth=1;
  };
  if(baseline) line(baseline.hours,"rgba(251,191,36,.85)",3,false);
  line(res.hours,"#38bdf8",4,true);
  const pk=res.hours[res.peak_hour];
  ctx.fillStyle="#fff"; ctx.beginPath(); ctx.arc(X(pk.hour),Y(pk.pm25_ug_m3),7,0,7); ctx.fill();
  ctx.strokeStyle="#38bdf8"; ctx.lineWidth=3; ctx.stroke();
}
document.querySelectorAll(".lang button").forEach(b=>b.onclick=()=>{
  lang=b.dataset.lang; localStorage.setItem("ara1024-lang",lang); applyLang(); });
document.querySelectorAll("[data-preset]").forEach(b=>b.onclick=()=>{
  const p=PRESETS[b.dataset.preset];
  ["traffic","industry","biomass","wind","rain"].forEach(k=>$(k).value=p[k]);
  $("inversion").checked=p.inversion; simulate(); });
["traffic","industry","biomass","wind","rain","inversion"].forEach(k=>$(k).addEventListener("input",simulate));
$("simulate").onclick=simulate;
$("pin").onclick=()=>{ baseline=last; $("unpin").style.display=""; if(last) render(last); };
$("unpin").onclick=()=>{ baseline=null; $("unpin").style.display="none"; if(last) render(last); };
applyLang(); simulate();
</script>
</body>
</html>
`
