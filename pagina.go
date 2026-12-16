package main

// Página do ARA 148: teal escuro, vidro, neon lima, anéis de hábitos
// como herói e checklist interativo de hábitos.
const paginaHTML = `<!DOCTYPE html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width,initial-scale=1">
<title>ARA 148 — Saúde Preventiva</title>
<style>
*{box-sizing:border-box}body{margin:0;font-family:Verdana,Geneva,sans-serif;
background:radial-gradient(900px 500px at 85% -10%,#0b4f45 0,transparent 60%),
radial-gradient(700px 420px at 0 110%,#07332e 0,transparent 55%),#04211f;
color:#eafff3;min-height:100vh}
header{max-width:1080px;margin:0 auto;padding:26px 18px 0}
h1{margin:0;font-size:34px}h1 span{color:#a3e635}
.sub{color:#7fc8bc;margin:6px 0 0}
main{max-width:1080px;margin:0 auto;padding:18px;display:grid;
grid-template-columns:.9fr 1.1fr;gap:16px}
@media(max-width:820px){main{grid-template-columns:1fr}}
.vidro{background:#ffffff0d;border:1px solid #ffffff22;border-radius:20px;
padding:20px;backdrop-filter:blur(14px);box-shadow:0 18px 40px #0008}
.heroi{text-align:center}
.aneis{width:min(330px,90%);margin:0 auto;display:block}
.anel{fill:none;stroke-linecap:round;transform:rotate(-90deg);
transform-origin:center;transition:stroke-dashoffset .6s}
.numero{font-size:64px;font-weight:bold;color:#a3e635;line-height:1;
text-shadow:0 0 26px #a3e63566}
.rotulo{color:#7fc8bc;font-size:13px;text-transform:uppercase;letter-spacing:2px}
.legenda{display:flex;flex-wrap:wrap;gap:8px;justify-content:center;margin-top:10px}
.legenda span{background:#ffffff10;border:1px solid #ffffff22;border-radius:999px;
padding:4px 12px;font-size:12px}
label{display:block;font-size:13px;color:#7fc8bc;margin:14px 0 4px}
label output{color:#bef264;font-weight:bold;float:right}
input[type=range]{width:100%;accent-color:#a3e635}
input[type=number],select{width:100%;background:#04211fcc;border:1px solid #2dd4bf55;
border-radius:12px;color:#eafff3;padding:9px;font:inherit}
.check{display:flex;gap:18px;margin-top:14px;flex-wrap:wrap}
button.acao{margin-top:18px;background:linear-gradient(90deg,#65a30d,#a3e635);
border:0;border-radius:999px;padding:12px 22px;font:inherit;font-weight:bold;
color:#1a2e05;cursor:pointer;box-shadow:0 0 22px #a3e63566}
.cartao{background:#ffffff10;border:1px solid #2dd4bf44;border-radius:16px;
padding:14px 16px;margin:10px 0}.cartao b{color:#5eead4}
.pontos{float:right;background:#a3e635;color:#1a2e05;border-radius:999px;
padding:2px 10px;font-weight:bold;font-size:13px}
.aviso{max-width:1080px;margin:0 auto 22px;padding:0 18px;color:#facc15;font-size:13px}
li{margin:6px 0}
</style></head><body>
<header><h1>ARA 148 · <span>Saúde Preventiva</span></h1>
<p class="sub">Sono, movimento e exames em linguagem simples — 127.0.0.1:1480</p></header>
<main>
<section class="vidro heroi" aria-label="Anéis de hábitos">
<svg class="aneis" viewBox="0 0 240 240" id="aneis" aria-hidden="true"></svg>
<div class="rotulo">pontuação geral dos hábitos</div>
<div class="numero" id="numero">–</div>
<p id="faixa"></p>
<div class="legenda" id="legenda"></div>
</section>
<section class="vidro">
<h2 style="margin-top:0">Checklist de hábitos</h2>
<label>Idade <output id="o-idade"></output></label>
<input type="range" id="idade" min="18" max="90" value="38">
<label>Horas de sono por noite <output id="o-sono"></output></label>
<input type="range" id="sono" min="4" max="11" step="0.5" value="6.5">
<label>Minutos de movimento por semana <output id="o-movimento"></output></label>
<input type="range" id="movimento" min="0" max="300" step="10" value="90">
<label>Litros de água por dia <output id="o-agua"></output></label>
<input type="range" id="agua" min="0" max="3.5" step="0.1" value="1.2">
<label>Porções de vegetais/frutas por dia <output id="o-vegetais"></output></label>
<input type="range" id="vegetais" min="0" max="8" step="0.5" value="3">
<label>Meses desde o último check-up</label>
<input type="number" id="checkup" min="0" max="120" value="14">
<label>Sexo biológico (para lembretes genéricos)</label>
<select id="sexo"><option value="">prefiro não informar</option>
<option value="feminino" selected>feminino</option>
<option value="masculino">masculino</option></select>
<div class="check">
<label><input type="checkbox" id="vacinas" checked> vacinas em dia</label>
<label><input type="checkbox" id="naofuma" checked> não fumo</label>
</div>
<button class="acao" id="avaliar">Fechar os anéis</button>
<div id="resultado"></div>
</section>
</main>
<p class="aviso">🌿 Conteúdo educacional: <b>não diagnostica nem prescreve</b>.
Metas e lembretes são genéricos para adultos; converse com um profissional
de saúde sobre o seu caso. Tudo roda local: nada sai da sua máquina.</p>
<script>
const cores=['#a3e635','#2dd4bf','#38bdf8','#84cc16','#facc15'];
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function mostrar(d){
 document.getElementById('numero').textContent=d.pontuacao_geral;
 document.getElementById('faixa').textContent=d.faixa;
 const svg=document.getElementById('aneis');
 svg.innerHTML=d.pilares.map((p,i)=>{
  const r=104-i*19,c=2*Math.PI*r;
  return '<circle cx="120" cy="120" r="'+r+'" fill="none" stroke="#ffffff18" stroke-width="13"/>'+
  '<circle class="anel" cx="120" cy="120" r="'+r+'" stroke="'+cores[i]+
  '" stroke-width="13" stroke-dasharray="'+c+'" stroke-dashoffset="'+
  (c*(1-p.pontos/100))+'"/>'}).join('');
 document.getElementById('legenda').innerHTML=d.pilares.map((p,i)=>
  '<span style="color:'+cores[i]+'">● '+esc(p.titulo)+' '+p.pontos+'</span>').join('');
 document.getElementById('resultado').innerHTML=
  d.pilares.map(p=>'<div class="cartao"><span class="pontos">'+p.pontos+
  '</span><b>'+esc(p.titulo)+'</b> · '+esc(p.situacao)+'<br><small>Meta: '+
  esc(p.meta)+'</small><br>'+esc(p.dica)+'</div>').join('')+
  '<h3>Lembretes para conversar no check-up</h3><ul>'+
  d.lembretes_exames.map(x=>'<li>'+esc(x)+'</li>').join('')+'</ul>'+
  '<h3>Plano da semana (pilares mais fracos)</h3><ol>'+
  d.plano_semana.map(x=>'<li>'+esc(x)+'</li>').join('')+'</ol>';
}
const campos=[['idade','o-idade',' anos'],['sono','o-sono',' h'],
 ['movimento','o-movimento',' min'],['agua','o-agua',' L'],
 ['vegetais','o-vegetais',' porções']];
function saidas(){campos.forEach(([id,o,suf])=>{
 document.getElementById(o).textContent=document.getElementById(id).value+suf})}
campos.forEach(([id])=>document.getElementById(id).oninput=saidas);saidas();
async function avaliar(){
 const corpo={idade:+document.getElementById('idade').value,
  sexo_biologico:document.getElementById('sexo').value,
  sono_horas:+document.getElementById('sono').value,
  movimento_minutos_semana:+document.getElementById('movimento').value,
  agua_litros_dia:+document.getElementById('agua').value,
  porcoes_vegetais_dia:+document.getElementById('vegetais').value,
  ultimo_checkup_meses:+document.getElementById('checkup').value,
  vacinas_em_dia:document.getElementById('vacinas').checked,
  nao_fuma:document.getElementById('naofuma').checked};
 const r=await fetch('/api/avaliar',{method:'POST',
  headers:{'content-type':'application/json'},body:JSON.stringify(corpo)});
 const d=await r.json();
 if(d.erro){document.getElementById('resultado').innerHTML='<p>⚠️ '+esc(d.erro)+'</p>';return}
 mostrar(d);
}
document.getElementById('avaliar').onclick=avaliar;
fetch('/api/demo').then(r=>r.json()).then(mostrar);
</script></body></html>
`
