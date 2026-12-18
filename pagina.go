package main

const pageHTML = `<!doctype html>
<html lang="en"><head><meta charset="utf-8"><meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 1904 — Ingredient Substitution Guide</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;background:radial-gradient(900px 520px at 12% -10%,#a78bfa33,transparent),radial-gradient(820px 520px at 112% 112%,#22d3ee2b,transparent),#070b14;color:#eef4fb}
.wrap{max-width:1180px;margin:auto;padding:22px}
header{display:flex;flex-wrap:wrap;gap:14px;align-items:center;justify-content:space-between}
.pill{display:inline-flex;flex-wrap:wrap;gap:6px;background:rgba(255,255,255,.08);border:1px solid rgba(255,255,255,.16);border-radius:999px;padding:6px;backdrop-filter:blur(12px)}
.pill button{border:0;border-radius:999px;padding:8px 16px;background:transparent;color:#dbe7f3;font-weight:700;cursor:pointer}
.pill button.on{background:linear-gradient(90deg,#a78bfa,#22d3ee);color:#0a0e16}
h1{font-size:clamp(30px,5vw,52px);margin:18px 0 4px;line-height:1.08}.sub{color:#a9bccd;max-width:780px;line-height:1.55}
.card{background:rgba(255,255,255,.07);border:1px solid rgba(255,255,255,.14);border-radius:26px;padding:22px;backdrop-filter:blur(14px);box-shadow:0 24px 60px rgba(0,0,0,.35);min-width:0;margin-top:20px}
.kpis{display:grid;grid-template-columns:repeat(auto-fit,minmax(150px,1fr));gap:14px;margin-top:18px}
.kpi{background:rgba(255,255,255,.06);border:1px solid rgba(255,255,255,.12);border-radius:20px;padding:16px;min-width:0}
.kpi b{font-size:30px;display:block;overflow-wrap:anywhere}.kpi span{color:#a9bccd;font-size:13px;text-transform:uppercase;letter-spacing:.08em}
.row{display:flex;flex-wrap:wrap;gap:10px;align-items:center;justify-content:space-between;padding:13px 16px;border-radius:16px;background:rgba(255,255,255,.06);margin-top:10px;border-left:6px solid #a78bfa}
.row.warn{border-left-color:#f87171}.row.best{border-left-color:#22d3ee;background:rgba(255,255,255,.1)}
textarea{width:100%;min-height:150px;border-radius:16px;border:1px solid rgba(255,255,255,.2);background:#050a12;color:#eef4fb;padding:14px;font-family:monospace}
.btn{border:0;border-radius:999px;padding:12px 24px;font-weight:800;background:linear-gradient(90deg,#a78bfa,#22d3ee);color:#0a0e16;cursor:pointer;margin-top:12px}
.note{color:#93a7ba;font-size:14px;line-height:1.55;margin-top:18px}
.bar{height:12px;border-radius:999px;background:rgba(255,255,255,.12);overflow:hidden;flex:1 1 140px;min-width:110px}
.bar i{display:block;height:100%;border-radius:999px;background:linear-gradient(90deg,#a78bfa,#22d3ee)}
.chip{display:inline-block;padding:4px 12px;border-radius:999px;background:rgba(255,255,255,.1);border:1px solid rgba(255,255,255,.18);font-size:13px;margin:2px}

.pairs{display:grid;gap:14px}
.pair{display:flex;flex-wrap:wrap;gap:12px;align-items:stretch}
.swapcard{flex:1 1 200px;min-width:170px;border-radius:20px;padding:18px;background:rgba(255,255,255,.06);border:2px solid rgba(167,139,250,.5)}
.swapcard.from{border-color:rgba(255,255,255,.35)}
.swapcard.to{background:linear-gradient(160deg,rgba(167,139,250,.35),rgba(34,211,238,.18));border-color:#a78bfa}
.swapcard.best{border-color:#22d3ee;box-shadow:0 0 0 2px rgba(34,211,238,.35)}
.swapcard b{font-size:21px;display:block;overflow-wrap:anywhere}
.swapcard .big{font-size:34px;font-weight:800;color:#22d3ee}
.swapcard p{color:#c8d6e4;line-height:1.5;margin:8px 0 0;font-size:14px}
.arrows{display:flex;align-items:center;font-size:30px;color:#22d3ee;font-weight:800}

</style></head><body><div class="wrap">
<header><div class="pill"><strong style="padding:8px 10px">ARA 1904</strong></div>
<nav class="pill" aria-label="Language"><button data-lang="en">EN</button><button data-lang="pt">PT</button><button data-lang="es">ES</button></nav></header>
<h1 data-i18n="title"></h1><p class="sub" data-i18n="subtitle"></p>
<section class="card"><h2 data-i18n="hero"></h2><div class="pairs" id="pairs"></div></section>
<div class="kpis"><div class="kpi"><span data-i18n="options"></span><b id="k-options">–</b></div><div class="kpi"><span data-i18n="best"></span><b id="k-best">–</b></div><div class="kpi"><span data-i18n="known"></span><b id="k-known">–</b></div><div class="kpi"><span data-i18n="contexts"></span><b id="k-ctx">–</b></div></div>
<section class="card"><h2 data-i18n="tryit"></h2><p class="note" data-i18n="tryhint"></p>
<textarea id="input"></textarea><br><button class="btn" id="run" data-i18n="run"></button>
<p id="msg" class="note"></p></section>
<p class="note" data-i18n="limits"></p>
</div>
<script>
const I18N={"en":{"title":"Ingredient Substitution Guide","subtitle":"Ranked swaps with ratios and flavor notes — private and offline.","hero":"Swap card pairs","swaps":"Substitutes ranked","ratio":"ratio","score":"score","contexts":"suits","known":"Known ingredients","options":"Options","best":"Best swap","avoided":"Avoiding","tryit":"Find a swap","tryhint":"Paste JSON like the example (ingredient, qty, unit, context, avoid) and search locally.","run":"Find substitutes","ok":"Swaps updated.","err":"Unknown ingredient or invalid JSON.","limits":"Honest limits: kitchen rules of thumb, not guarantees. Allergen tags are not medical advice — read labels if you have an allergy."},"pt":{"title":"Guia de Substituições de Ingredientes","subtitle":"Trocas ordenadas com proporções e notas de sabor — privado e offline.","hero":"Cartas de troca","swaps":"Substitutos ordenados","ratio":"proporção","score":"nota","contexts":"serve para","known":"Ingredientes conhecidos","options":"Opções","best":"Melhor troca","avoided":"Evitando","tryit":"Encontre uma troca","tryhint":"Cole JSON como o exemplo (ingredient, qty, unit, context, avoid) e busque localmente.","run":"Buscar substitutos","ok":"Trocas atualizadas.","err":"Ingrediente desconhecido ou JSON inválido.","limits":"Limites honestos: regras práticas de cozinha, não garantias. Marcas de alérgenos não são conselho médico — leia rótulos se tiver alergia."},"es":{"title":"Guía de Sustituciones de Ingredientes","subtitle":"Cambios ordenados con proporciones y notas de sabor — privado y sin conexión.","hero":"Cartas de cambio","swaps":"Sustitutos ordenados","ratio":"proporción","score":"nota","contexts":"sirve para","known":"Ingredientes conocidos","options":"Opciones","best":"Mejor cambio","avoided":"Evitando","tryit":"Encuentra un cambio","tryhint":"Pega JSON como el ejemplo (ingredient, qty, unit, context, avoid) y busca localmente.","run":"Buscar sustitutos","ok":"Cambios actualizados.","err":"Ingrediente desconocido o JSON no válido.","limits":"Límites honestos: reglas prácticas de cocina, no garantías. Las marcas de alérgenos no son consejo médico: lee etiquetas si tienes alergia."}};
let lang=localStorage.getItem("ara1904-lang")||"en"; if(!I18N[lang])lang="en";
let data=null;
function apply(){document.documentElement.lang=lang==="pt"?"pt-BR":lang;
 document.querySelectorAll("[data-i18n]").forEach(e=>e.textContent=I18N[lang][e.dataset.i18n]||"");
 document.querySelectorAll("[data-lang]").forEach(b=>b.classList.toggle("on",b.dataset.lang===lang));
 if(data)render();}
function el(id){return document.getElementById(id);}
function esc(s){return String(s).replace(/&/g,"&amp;").replace(/</g,"&lt;");}

function render(){const d=data,t=I18N[lang];
 el("k-options").textContent=d.substitutes.length;
 el("k-best").textContent=d.substitutes.length?d.substitutes[0].name:"—";
 el("k-known").textContent=d.known.length;
 el("k-ctx").textContent=d.context||"—";
 el("pairs").innerHTML=d.substitutes.map((s,i)=>'<div class="pair">'
  +'<article class="swapcard from"><b>'+esc(d.ingredient)+'</b><div class="big">'+d.qty+" "+esc(d.unit)+"</div></article>"
  +'<div class="arrows">⇄</div>'
  +'<article class="swapcard to'+(i===0?" best":"")+'"><b>'+esc(s.name)+'</b><div class="big">'+s.qty+" "+esc(s.unit)+"</div>"
  +"<p>"+t.ratio+" x"+s.ratio+" · "+t.score+" "+s.score+" · "+t.contexts+" "+s.contexts.join("/")
  +(s.tags.length?" · "+s.tags.join(", "):"")+"</p><p>"+esc(s.note[lang])+"</p></article></div>").join("")
  +'<p class="note">'+t.known+": "+d.known.join(", ")+"</p>";}

document.querySelectorAll("[data-lang]").forEach(b=>b.onclick=()=>{lang=b.dataset.lang;localStorage.setItem("ara1904-lang",lang);apply();});
el("run").onclick=async()=>{try{const r=await fetch("/api/swap",{method:"POST",headers:{"Content-Type":"application/json"},body:el("input").value});
 if(!r.ok)throw 0; data=await r.json(); render(); el("msg").textContent=I18N[lang].ok;}
 catch(e){el("msg").textContent=I18N[lang].err;}};
fetch("/api/demo").then(r=>r.json()).then(d=>{data=d;apply();});
el("input").value=JSON.stringify({"ingredient": "butter", "qty": 200, "unit": "g", "context": "baking", "avoid": ["dairy"]},null,2);
apply();
</script></body></html>
`
