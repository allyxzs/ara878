package main

// UI-objeto do ARA 878: mesa de card game com playmat, cartas em leque
// com sleeves coloridos e o booster lacrado esperando o clique.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 878 · Cartas Colecionáveis — a mesa do booster</title>
<style>
*{box-sizing:border-box}body{margin:0;background:#14100c;color:#f3e9d2;font-family:Georgia,serif;padding:18px}
.mesa{max-width:1020px;margin:0 auto;background:radial-gradient(ellipse at 50% 30%,#2e4a3a,#1e3328 70%);
border:6px solid #241608;border-radius:18px;padding:22px 26px 26px;box-shadow:0 22px 46px #000c,inset 0 0 60px #0007}
h1{margin:0;font-size:27px}.sub{color:#bcd3c2;font-style:italic;font-size:14px}
.leque{position:relative;height:330px;margin-top:8px}
.carta{position:absolute;left:50%;bottom:6px;width:168px;height:236px;margin-left:-84px;border-radius:12px;
background:#f3e9d2;color:#33241a;border:4px solid #221a12;padding:10px;cursor:pointer;
transform-origin:50% 115%;transition:transform .35s ease,box-shadow .35s;box-shadow:0 10px 22px #000a}
.carta:hover{box-shadow:0 22px 34px #000c;z-index:30!important}
.carta .nome{font-weight:bold;font-size:14.5px;line-height:1.15;min-height:34px}
.carta .arte{height:86px;border-radius:6px;margin:6px 0;display:grid;place-items:center;font-size:40px}
.carta .tipo{font-size:11.5px;font-style:italic;color:#6b543e}
.carta .texto{font-size:12px;margin-top:5px;line-height:1.35}
.carta .custo{position:absolute;top:6px;right:8px;width:26px;height:26px;border-radius:50%;
background:#44583c;color:#f3e9d2;display:grid;place-items:center;font-family:monospace;font-weight:bold}
.carta .pv{position:absolute;bottom:8px;right:10px;background:#221a12;color:#f3e9d2;border-radius:6px;
padding:2px 9px;font-family:monospace;font-weight:bold}
.carta .rar{position:absolute;bottom:10px;left:10px;width:12px;height:12px;transform:rotate(45deg)}
.controles{display:flex;gap:14px;flex-wrap:wrap;align-items:end}
button{background:#e8b34b;color:#33241a;border:2px solid #241608;border-radius:8px;padding:11px 18px;
font:inherit;font-weight:bold;cursor:pointer;box-shadow:0 4px 0 #241608}
button:active{transform:translateY(3px);box-shadow:0 1px 0 #241608}
input{background:#241608;color:#f3e9d2;border:1px solid #bcd3c2;border-radius:5px;padding:8px;font:inherit}
label{font-size:13px;color:#bcd3c2;display:flex;flex-direction:column;gap:4px}
#registro{background:#101b14cc;border:1px dashed #bcd3c2;border-radius:6px;padding:12px 14px;margin-top:16px;
font-family:monospace;font-size:13.5px;white-space:pre-wrap;min-height:70px}
.rodape{margin-top:12px;color:#bcd3c2;font-size:13px;font-style:italic}
</style></head><body>
<div class="mesa">
 <h1>🃏 Mesa de Cartas · ARA 878</h1>
 <div class="sub">cartas, raridades e balanceamento — só nesta máquina, 127.0.0.1:8780</div>
 <div class="leque" id="leque">embaralhando…</div>
 <div class="controles">
  <label>semente do booster <input id="semente" type="number" value="878" style="width:110px"></label>
  <button id="abrir">ABRIR BOOSTER (15 cartas)</button>
  <button id="analisar">ANALISAR O SET</button>
 </div>
 <div id="registro">o leque mostra as raras e a mítica do set Marés de Vidro. passe o mouse, clique numa carta, ou rasgue um booster.</div>
 <div class="rodape">mesma semente, mesmo booster — dá para conferir o lacre depois. eficiência = (poder+vida) ÷ custo; a régua das comuns é 2,2.</div>
</div>
<script>
const $=id=>document.getElementById(id);
const cores={comum:"#b8a88a",incomum:"#7fb069",rara:"#e8b34b",mitica:"#c0392b"};
const icones=["🦀","⛵","🕊️","🗼","🌊","⚓","🧜","🐙","🐠","✨"];
let cartas=[];
function desenhar(lista){
  const leque=$("leque"); leque.innerHTML="";
  const n=lista.length;
  lista.forEach((c,i)=>{
    const ang=n>1?-32+64*i/(n-1):0;
    const el=document.createElement("div"); el.className="carta"; el.style.zIndex=i;
    el.style.transform="rotate("+ang+"deg) translateY("+(Math.abs(ang)*0.55)+"px)";
    el.innerHTML="<div class=\"custo\">"+c.custo+"</div><div class=\"nome\">"+c.nome+"</div>"+
      "<div class=\"arte\" style=\"background:linear-gradient(160deg,"+cores[c.raridade]+"55,#2e2118)\">"+icones[i%icones.length]+"</div>"+
      "<div class=\"tipo\">"+c.tipo+"</div><div class=\"texto\">"+c.texto+"</div>"+
      "<div class=\"rar\" style=\"background:"+cores[c.raridade]+"\"></div><div class=\"pv\">"+c.poder+"/"+c.vida+"</div>";
    el.onmouseenter=()=>el.style.transform="rotate(0deg) translateY(-34px) scale(1.14)";
    el.onmouseleave=()=>el.style.transform="rotate("+ang+"deg) translateY("+(Math.abs(ang)*0.55)+"px)";
    el.onclick=()=>{$("registro").textContent=c.nome+" ("+c.raridade+", custo "+c.custo+", "+c.poder+"/"+c.vida+")\neficiência "+c.eficiencia.toFixed(2)+" → "+c.veredito;};
    leque.appendChild(el);
  });
}
async function carregar(){
  const d=await (await fetch("/api/demo")).json(); cartas=d.cartas;
  desenhar(cartas.filter(c=>c.raridade==="rara"||c.raridade==="mitica"||c.raridade==="incomum"));
}
$("abrir").onclick=async()=>{
  const r=await fetch("/api/booster",{method:"POST",headers:{"content-type":"application/json"},
    body:JSON.stringify({semente:+$("semente").value})});
  const d=await r.json();
  desenhar(d.pacote.slice(-7));
  $("registro").textContent="booster da semente "+$("semente").value+":\n"+
    d.pacote.map((c,i)=>String(i+1).padStart(2)+". "+c.nome+" ("+c.raridade+")").join("\n");
};
$("analisar").onclick=async()=>{
  const d=await (await fetch("/api/demo")).json();
  $("registro").textContent=d.analise;
};
carregar();
</script></body></html>
`
