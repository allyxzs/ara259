package main

// UI: roxo neon arcade — membros por classe em colunas, calendário de
// raids fictício, números grandes e pílulas de navegação.

const pagina = `<!doctype html>
<html lang="pt-BR"><head><meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 259 · Games em Comunidade</title>
<style>
:root{--bg:#12041f;--roxo:#a855f7;--neon:#e879f9;--texto:#f5efff;--muted:#c4b5e0}
*{box-sizing:border-box}body{margin:0;font-family:system-ui,sans-serif;color:var(--texto);
background:radial-gradient(900px 500px at 85% -10%,#4c1d95 0,transparent 60%),
repeating-linear-gradient(0deg,transparent 0 47px,rgba(168,85,247,.07) 47px 48px),var(--bg);padding:28px}
header{display:flex;justify-content:space-between;gap:16px;flex-wrap:wrap;align-items:center}
h1{margin:0;font-size:34px;text-shadow:0 0 22px rgba(232,121,249,.55)}h1 span{color:var(--neon)}
.pilulas{display:flex;gap:8px}.pilulas a{color:var(--texto);text-decoration:none;padding:8px 16px;
border:1px solid #6d28d9;border-radius:999px;background:rgba(76,29,149,.35);backdrop-filter:blur(8px)}
.pilulas a.ativo{background:linear-gradient(90deg,var(--roxo),var(--neon));color:#1b0533;font-weight:800}
.numeros{display:grid;grid-template-columns:repeat(3,1fr);gap:14px;margin:22px 0}
@media(max-width:900px){.numeros{grid-template-columns:1fr}.classes{grid-template-columns:1fr 1fr!important}}
.cartao{background:rgba(46,16,101,.42);border:1px solid #6d28d9;border-radius:24px;padding:22px;
backdrop-filter:blur(10px);box-shadow:0 18px 40px rgba(0,0,0,.45),inset 0 0 0 1px rgba(232,121,249,.12)}
.numero b{font-size:46px;color:var(--neon);display:block;text-shadow:0 0 18px rgba(232,121,249,.6)}
.numero small{color:var(--muted)}
.classes{display:grid;grid-template-columns:repeat(4,1fr);gap:14px}
.coluna h3{margin-top:0;text-transform:uppercase;letter-spacing:1px;color:var(--neon)}
.jogador{border:1px solid #6d28d9;border-radius:14px;padding:10px 12px;margin-bottom:10px;
background:rgba(18,4,31,.55)}
.jogador.party{border-color:var(--neon);box-shadow:0 0 14px rgba(232,121,249,.35)}
.jogador small{color:var(--muted);display:block}
.selo{float:right;font-size:11px;font-weight:800;color:#1b0533;background:var(--neon);
border-radius:999px;padding:2px 9px}
table{width:100%;border-collapse:collapse}th,td{padding:9px 6px;text-align:left;
border-bottom:1px solid #6d28d9}.pronto{color:#4ade80;font-weight:700}.faltando{color:#fbbf24;font-weight:700}
textarea{width:100%;min-height:130px;border-radius:14px;border:1px solid #6d28d9;
background:#180733;color:var(--texto);padding:12px}
button{background:linear-gradient(90deg,var(--roxo),var(--neon));color:#1b0533;border:0;
border-radius:999px;padding:11px 22px;font-weight:800;cursor:pointer}
pre{white-space:pre-wrap;color:#f0abfc}footer{color:var(--muted);margin-top:20px;font-size:13px}
</style></head><body>
<header><div><h1>ARA 259 · <span>Games em Comunidade</span></h1>
<p id="guilda">Clãs, guildas e eventos de jogadores.</p></div>
<nav class="pilulas"><a class="ativo" href="#classes">Classes</a><a href="#raids">Raids</a>
<a href="#montar">Montar party</a></nav></header>
<section class="numeros">
<div class="cartao numero"><b id="n-membros">–</b><small>membros na guilda</small></div>
<div class="cartao numero"><b id="n-nivel">–</b><small>nível médio</small></div>
<div class="cartao numero"><b id="n-presenca">–</b><small>presença média nos eventos</small></div>
</section>
<section class="cartao" id="classes"><h2>Membros por classe — party da raid em neon</h2>
<div class="classes" id="colunas"></div><div id="alertas"></div></section>
<section class="cartao" id="raids" style="margin-top:20px"><h2>Calendário de raids e eventos</h2>
<div id="eventos"></div></section>
<section class="cartao" id="montar" style="margin-top:20px"><h2>Montar party da minha guilda (JSON)</h2>
<p>Cole o JSON da guilda (membros e eventos), como em <code>exemplo/guilda.json</code>. Nada sai desta máquina.</p>
<textarea id="entrada" aria-label="JSON da guilda"></textarea>
<p><button id="botao">Montar party</button></p><pre id="saida"></pre></section>
<footer>ARA 259 · roda só em 127.0.0.1:2590 · guilda e raids da demo são fictícios</footer>
<script>
const esc=s=>String(s).replace(/[&<>"]/g,c=>({'&':'&amp;','<':'&lt;','>':'&gt;','"':'&quot;'}[c]));
function mostrar(r){
 document.getElementById('guilda').textContent=r.guilda;
 document.getElementById('n-membros').textContent=r.total_membros;
 document.getElementById('n-nivel').textContent=r.nivel_medio.toFixed(1);
 document.getElementById('n-presenca').textContent=r.presenca_media_percentual.toFixed(1)+'%';
 document.getElementById('colunas').innerHTML=['tanque','curandeiro','suporte','dano'].map(classe=>
  '<div class="coluna"><h3>'+classe+'</h3>'+(r.por_classe[classe]||[]).map(m=>
   '<div class="jogador'+(m.na_party?' party':'')+'">'+(m.na_party?'<span class="selo">PARTY</span>':'')+
   '<b>'+esc(m.nick)+'</b><small>nível '+m.nivel+' · presença '+m.presenca_percentual.toFixed(0)+'%</small></div>'
  ).join('')+'</div>').join('');
 let html='<table><tr><th>Data</th><th>Evento</th><th>Tipo</th><th>Nível mín.</th><th>Aptos</th><th>Estado</th></tr>';
 for(const e of r.eventos)html+='<tr><td>'+e.data+' '+e.hora+'</td><td>'+esc(e.titulo)+'</td><td>'+
  esc(e.tipo)+'</td><td>'+e.minimo_nivel+'</td><td>'+e.aptos+'/'+e.vagas+'</td><td class="'+
  (e.pronto?'pronto':'faltando')+'">'+(e.pronto?'pronto':'faltando gente')+'</td></tr>';
 document.getElementById('eventos').innerHTML=html+'</table>';
 document.getElementById('alertas').innerHTML=r.alertas.length?
  '<h3>Alertas</h3><ul>'+r.alertas.map(a=>'<li>'+esc(a)+'</li>').join('')+'</ul>':'';
}
fetch('/api/demo').then(r=>r.json()).then(mostrar);
document.getElementById('botao').onclick=async()=>{
 const resp=await fetch('/api/montar',{method:'POST',headers:{'Content-Type':'application/json'},
  body:document.getElementById('entrada').value});
 const d=await resp.json();
 document.getElementById('saida').textContent=d.erro?('Erro: '+d.erro):
  'Party montada: '+d.party.length+' jogadores · '+d.reservas.length+' reservas';
 if(!d.erro)mostrar(d);};
</script></body></html>
`
