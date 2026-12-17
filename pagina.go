package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1140 — Hearing Companion</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#3b1d7a,transparent),radial-gradient(820px 520px at 112% 112%,#083344,transparent),#0d0721;color:#f3efff}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#ddd2ff;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a78bfa,#22d3ee);color:#160a33}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px}.sub{color:#c4b5e8;max-width:760px;line-height:1.55}
.grid{display:grid;grid-template-columns:minmax(280px,460px) 1fr;gap:18px;margin-top:22px}
@media(max-width:860px){.grid{grid-template-columns:1fr}}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0}
.waves{display:flex;align-items:center;gap:5px;height:110px;margin:8px 0 4px}
.waves i{flex:1;border-radius:99px;background:linear-gradient(180deg,#22d3ee,#a78bfa);animation:pulse 1.6s ease-in-out infinite alternate;min-height:10px}
@keyframes pulse{from{transform:scaleY(.35)}to{transform:scaleY(1)}}
.big{font-size:clamp(48px,8vw,72px);font-weight:800;line-height:1}.unit{color:#67e8f9;font-size:22px}
.meter{position:relative;height:26px;border-radius:99px;background:linear-gradient(90deg,#22d3ee,#a78bfa 45%,#e879f9 72%,#fb7185);margin:18px 0 8px;overflow:visible}
.needle{position:absolute;top:-7px;width:5px;height:40px;border-radius:3px;background:#fff;box-shadow:0 0 16px #22d3ee;transition:left .6s}
.marks{display:flex;justify-content:space-between;color:#b9a8e8;font-size:12px;flex-wrap:wrap;gap:6px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(140px,1fr));gap:14px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:28px;display:block;overflow-wrap:anywhere}.kpi span{color:#c4b5e8;font-size:12px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;justify-content:space-between;padding:12px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #a78bfa}
.bar{height:10px;border-radius:99px;background:rgba(255,255,255,.12);margin-top:8px;overflow:hidden}
.bar i{display:block;height:100%;border-radius:99px;background:linear-gradient(90deg,#a78bfa,#22d3ee)}
textarea{width:100%;min-height:140px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#150b30;color:#f3efff;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 22px;font-weight:800;background:linear-gradient(90deg,#a78bfa,#22d3ee);color:#160a33;cursor:pointer;margin-top:12px}
.note{color:#b9a8e8;font-size:14px;line-height:1.55;margin-top:16px}
.urgent{border:1px solid rgba(251,113,133,.55);background:rgba(251,113,133,.12);border-radius:22px;padding:18px 22px;margin-top:18px;line-height:1.55}
label{display:block;margin-top:14px;color:#ddd2ff;font-weight:700}
input[type=range]{width:100%;accent-color:#a78bfa}
</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1140</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<div class="grid">
<section class="card"><h2 data-i18n="meter"></h2>
<div class="waves" id="waves"></div>
<div class="big"><span id="maxdose">–</span><span class="unit"> %</span></div>
<p><span data-i18n="maxday"></span>: <strong id="maxday">–</strong> · <strong id="status">–</strong></p>
<div class="meter"><div class="needle" id="needle" style="left:90%"></div></div>
<div class="marks"><span>0%</span><span>50%</span><span>100%</span><span>200%+</span></div>
<p class="note" data-i18n="estimated"></p></section>
<section class="card"><div class="kpis">
<div class="kpi"><span data-i18n="avgdaily"></span><b id="k-avg">–</b></div>
<div class="kpi"><span data-i18n="totaldose"></span><b id="k-total">–</b></div>
<div class="kpi"><span data-i18n="checklist"></span><b id="k-care">–</b></div>
<div class="kpi"><span data-i18n="top"></span><b id="k-top">–</b></div></div>
<h2 data-i18n="contributors"></h2><div id="entries"></div>
<h2 data-i18n="alerts"></h2><div id="alerts"></div>
<p class="note"><span data-i18n="missing"></span>: <span id="missing">–</span></p></section>
</div>
<section class="card" style="margin-top:18px"><h2 data-i18n="quick"></h2><p class="note" data-i18n="quickhint"></p>
<label><span data-i18n="level"></span>: <span id="dbv">94</span> dB</label>
<input type="range" id="db" min="40" max="115" value="94">
<label><span data-i18n="minutes"></span>: <span id="minv">120</span></label>
<input type="range" id="mins" min="5" max="480" step="5" value="120">
<p class="big" style="font-size:42px"><span id="quickdose">–</span><span class="unit"> %</span></p>
<p class="note" id="quickresult"></p></section>
<section class="card" style="margin-top:18px"><h2 data-i18n="try"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="analyze"></button>
<p id="msg" class="note"></p></section>
<div class="urgent"><strong data-i18n="urgent"></strong><p data-i18n="urgentbody"></p></div>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={
en:{title:"Hearing Companion",subtitle:"A local companion for hearing routines and care: log activities with the sound level you estimate, see the estimated daily dose, and keep hearing-aid care on track — private and offline.",meter:"Estimated exposure meter",maxday:"Highest-dose day",avgdaily:"Average daily dose",totaldose:"Total dose in log",checklist:"Care checklist",top:"Top contributor",contributors:"Activities by estimated dose",quick:"Quick dose estimator",quickhint:"Move the sliders. This is an estimate from the level you inform — this page does not measure sound and your computer is not measuring decibels here.",minutes:"Minutes",level:"Estimated level",quickresult:"of one daily dose (85 dB for 8 h = 100%, 3 dB exchange).",try:"Analyze your routine log",tryhint:"Paste JSON like the example ({entries:[...], hearingAidCare:{...}}) and analyze locally.",analyze:"Analyze",urgent:"Seek urgent care",urgentbody:"Sudden hearing loss, sudden one-sided tinnitus, or severe dizziness need urgent medical attention — do not wait for a routine appointment.",limits:"Honest limits: an educational estimate from levels you report, using the 85 dB/8 h criterion with a 3 dB exchange. It is not a sound measurement, not a diagnosis, and does not replace an audiologist or ENT doctor.",estimated:"Estimated from user-reported levels only. Nothing here measures real decibels.",low:"low",moderate:"moderate",high:"high",very_high:"very high",ok:"Analysis updated.",err:"Invalid JSON or entries.",allowed:"allowed",share:"share",cleaned:"hearing aids cleaned",batteryChecked:"battery checked",protectionUsed:"hearing protection used",quietBreaks:"quiet breaks taken",dryStorage:"stored dry in case",dose_over_100:"A day reached at least 100% of the estimated daily dose.",dose_over_200:"A day reached at least 200% of the estimated daily dose — plan quieter days and protection.",very_loud_entry:"An entry is estimated at 100 dB or more — very loud; protection and short time matter.",protection_missing:"Loud activities logged but hearing protection was not marked as used.",quiet_breaks_missing:"High-dose day without quiet breaks marked.",care_incomplete:"Care checklist is incomplete.",alerts:"Alerts",missing:"Checklist missing",none:"nothing"},
pt:{title:"Companheiro de Audição",subtitle:"Companheiro local para rotinas e cuidados de audição: registre atividades com o nível sonoro que você estima, veja a dose diária estimada e mantenha os cuidados com o aparelho auditivo em dia — privado e offline.",meter:"Medidor de exposição estimada",maxday:"Dia de maior dose",avgdaily:"Dose diária média",totaldose:"Dose total no registro",checklist:"Checklist de cuidados",top:"Maior contribuição",contributors:"Atividades por dose estimada",quick:"Estimador rápido de dose",quickhint:"Mova os controles. É uma estimativa a partir do nível que você informa — esta página não mede som e seu computador não está medindo decibéis aqui.",minutes:"Minutos",level:"Nível estimado",quickresult:"de uma dose diária (85 dB por 8 h = 100%, troca de 3 dB).",try:"Analise seu registro de rotina",tryhint:"Cole JSON como o exemplo ({entries:[...], hearingAidCare:{...}}) e analise localmente.",analyze:"Analisar",urgent:"Procure atendimento urgente",urgentbody:"Perda auditiva súbita, zumbido unilateral súbito ou tontura intensa precisam de atendimento médico urgente — não espere uma consulta de rotina.",limits:"Limites honestos: estimativa educacional a partir dos níveis que você informa, pelo critério 85 dB/8 h com troca de 3 dB. Não é medição de som, não é diagnóstico e não substitui audiologista ou otorrino.",estimated:"Estimado só a partir de níveis informados pelo usuário. Nada aqui mede decibéis reais.",low:"baixa",moderate:"moderada",high:"alta",very_high:"muito alta",ok:"Análise atualizada.",err:"JSON ou registros inválidos.",allowed:"permitido",share:"participação",cleaned:"aparelho auditivo limpo",batteryChecked:"bateria conferida",protectionUsed:"proteção auditiva usada",quietBreaks:"pausas silenciosas feitas",dryStorage:"guardado seco no estojo",dose_over_100:"Um dia atingiu pelo menos 100% da dose diária estimada.",dose_over_200:"Um dia atingiu pelo menos 200% da dose diária estimada — planeje dias mais silenciosos e proteção.",very_loud_entry:"Um registro está estimado em 100 dB ou mais — muito alto; proteção e pouco tempo importam.",protection_missing:"Atividades altas registradas, mas a proteção auditiva não foi marcada como usada.",quiet_breaks_missing:"Dia de dose alta sem pausas silenciosas marcadas.",care_incomplete:"Checklist de cuidados incompleto.",alerts:"Alertas",missing:"Falta no checklist",none:"nada"},
es:{title:"Compañero de Audición",subtitle:"Compañero local para rutinas y cuidados de la audición: registra actividades con el nivel sonoro que estimas, ve la dosis diaria estimada y mantén al día el cuidado de los audífonos — privado y sin conexión.",meter:"Medidor de exposición estimada",maxday:"Día de mayor dosis",avgdaily:"Dosis diaria media",totaldose:"Dosis total en el registro",checklist:"Lista de cuidados",top:"Mayor contribución",contributors:"Actividades por dosis estimada",quick:"Estimador rápido de dosis",quickhint:"Mueve los controles. Es una estimación a partir del nivel que informas — esta página no mide sonido y tu computadora no está midiendo decibeles aquí.",minutes:"Minutos",level:"Nivel estimado",quickresult:"de una dosis diaria (85 dB durante 8 h = 100%, intercambio de 3 dB).",try:"Analiza tu registro de rutina",tryhint:"Pega JSON como el ejemplo ({entries:[...], hearingAidCare:{...}}) y analiza localmente.",analyze:"Analizar",urgent:"Busca atención urgente",urgentbody:"La pérdida auditiva súbita, el acúfeno unilateral súbito o el mareo intenso necesitan atención médica urgente — no esperes una cita de rutina.",limits:"Límites honestos: estimación educativa a partir de los niveles que informas, con el criterio 85 dB/8 h e intercambio de 3 dB. No es una medición de sonido, no es un diagnóstico y no sustituye a un audiólogo ni a un otorrino.",estimated:"Estimado solo a partir de niveles informados por el usuario. Nada aquí mide decibeles reales.",low:"baja",moderate:"moderada",high:"alta",very_high:"muy alta",ok:"Análisis actualizado.",err:"JSON o registros no válidos.",allowed:"permitido",share:"participación",cleaned:"audífonos limpios",batteryChecked:"batería revisada",protectionUsed:"protección auditiva usada",quietBreaks:"pausas silenciosas hechas",dryStorage:"guardado seco en el estuche",dose_over_100:"Un día alcanzó al menos el 100% de la dosis diaria estimada.",dose_over_200:"Un día alcanzó al menos el 200% de la dosis diaria estimada — planifica días más silenciosos y protección.",very_loud_entry:"Un registro se estima en 100 dB o más — muy alto; importan la protección y poco tiempo.",protection_missing:"Actividades altas registradas, pero la protección auditiva no se marcó como usada.",quiet_breaks_missing:"Día de dosis alta sin pausas silenciosas marcadas.",care_incomplete:"Lista de cuidados incompleta.",alerts:"Alertas",missing:"Falta en la lista",none:"nada"}};
let lang=localStorage.getItem("ara1140-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
const waves=document.getElementById("waves");
for(let i=0;i<36;i++){const b=document.createElement("i");b.style.height=(18+Math.abs(Math.sin(i*0.7))*82)+"px";b.style.animationDelay=(i*0.06)+"s";waves.appendChild(b);}
function quick(){const db=+document.getElementById("db").value,mins=+document.getElementById("mins").value;
 document.getElementById("dbv").textContent=db;document.getElementById("minv").textContent=mins;
 const allowed=480/Math.pow(2,(db-85)/3),dose=mins/allowed*100;
 document.getElementById("quickdose").textContent=dose.toFixed(1);
 document.getElementById("quickresult").textContent=dose.toFixed(1)+"% "+I18N[lang].quickresult+" "+I18N[lang].allowed+": "+allowed.toFixed(0)+" min.";}
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]);
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 quick(); if(data)render();}
function render(){const d=data,t=I18N[lang];
 document.getElementById("maxdose").textContent=d.maxDailyDosePct.toFixed(1);
 document.getElementById("maxday").textContent=d.maxDay;
 document.getElementById("status").textContent=t[d.status];
 document.getElementById("needle").style.left=Math.min(99,d.maxDailyDosePct/220*100)+"%";
 document.getElementById("k-avg").textContent=d.avgDailyDosePct.toFixed(1)+"%";
 document.getElementById("k-total").textContent=d.totalDosePct.toFixed(1)+"%";
 document.getElementById("k-care").textContent=d.checklist.done+"/"+d.checklist.total;
 document.getElementById("k-top").textContent=d.topActivity;
 document.getElementById("entries").innerHTML=d.entries.map(e=>'<div class="row"><div style="flex:1;min-width:200px"><strong>'+e.activity+'</strong><div class="bar"><i style="width:'+Math.min(100,e.dosePct/2.2)+'%"></i></div></div><span>'+e.date+' · '+e.minutes+' min · '+e.estimatedDb+' dB · '+e.dosePct.toFixed(1)+'% · '+t.share+' '+e.sharePct.toFixed(1)+'%</span></div>').join("");
 document.getElementById("alerts").innerHTML=d.alerts.map(a=>'<div class="row"><span>'+(t[a]||a)+'</span></div>').join("");
 document.getElementById("missing").textContent=d.checklist.missing.length?d.checklist.missing.map(m=>t[m]||m).join(", "):t.none;}
document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1140-lang",lang);apply();});
document.getElementById("db").oninput=quick;document.getElementById("mins").oninput=quick;
document.getElementById("run").onclick=async()=>{try{const r=await fetch("/api/analyze",{method:"POST",headers:{"Content-Type":"application/json"},body:document.getElementById("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); document.getElementById("msg").textContent=I18N[lang].ok;}
 catch(e){document.getElementById("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
document.getElementById("input").value=JSON.stringify({entries:[{date:"2026-12-17",activity:"Live music rehearsal",minutes:120,estimatedDb:94},{date:"2026-12-17",activity:"Quiet reading",minutes:60,estimatedDb:45}],hearingAidCare:{cleaned:true,batteryChecked:true,protectionUsed:false,quietBreaks:true,dryStorage:true}},null,2);
apply();
</script></body></html>`
