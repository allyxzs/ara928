package main

// UI-objeto: um terrário de vidro com criaturinhas pixeladas dentro.
// Cor = camuflagem, tamanho = tamanho, olhos = visão, perninhas =
// velocidade. A animação reproduz as gerações da evolução real da API.
const pagina = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>ARA 928 — Vida Artificial</title>
<style>
  * { box-sizing: border-box; }
  body { margin:0; font-family: Georgia, 'Times New Roman', serif; color:#dcead2;
    background: radial-gradient(1000px 560px at 50% -10%, #1d3a26, #0b1710 65%); min-height:100vh; }
  .sala { max-width:1020px; margin:0 auto; padding:26px 20px 40px; }
  .placa { display:inline-block; border:2px solid #4f7a3a; border-radius:6px; padding:10px 18px;
    background:linear-gradient(180deg,#233d1c,#16280f); box-shadow: inset 0 1px 0 #a8d8a055, 0 4px 14px #0009; }
  .placa h1 { margin:0; font-size:26px; font-weight:normal; color:#cdeeb8; }
  .placa p { margin:3px 0 0; font-size:13.5px; color:#9dbb92; font-style:italic; }
  .selo { float:right; border:1.5px dashed #6fa354; color:#a8d8a0; border-radius:50%;
    width:94px; height:94px; display:flex; align-items:center; text-align:center; font-size:11px;
    padding:8px; transform:rotate(-7deg); line-height:1.35; }
  .terrario { position:relative; margin-top:26px; height:430px; overflow:hidden;
    border:3px solid #9fc6b8; border-bottom:14px solid #5a4632; border-radius:190px 190px 18px 18px;
    background: linear-gradient(180deg, #bfe3d8 0%, #dff0d9 34%, #a8c98a 62%, #6d8f4e 78%, #4a3826 78.2%, #3a2b1c 100%);
    box-shadow: inset 0 0 60px #ffffff55, 0 16px 40px #000a; }
  .terrario::after { content:""; position:absolute; left:6%; top:4%; width:16%; height:52%;
    border-radius:50%; background:linear-gradient(180deg,#ffffff88,#ffffff00); transform:rotate(14deg); }
  .sol { position:absolute; right:12%; top:9%; width:54px; height:54px; border-radius:50%;
    background:radial-gradient(circle,#fff3b0,#f2c94c); box-shadow:0 0 34px #f2c94c99; }
  .planta { position:absolute; bottom:21%; font-size:44px; filter:drop-shadow(0 3px 2px #0005); }
  .pedra { position:absolute; bottom:20.5%; background:#8b8f85; border-radius:46% 54% 40% 42%;
    box-shadow:inset -6px -6px 0 #0003; }
  #criaturas { position:absolute; inset:0; }
  .criatura { position:absolute; transform:translate(-50%,-100%); image-rendering:pixelated;
    transition:left .5s ease, bottom .5s ease; }
  .chao-info { position:absolute; left:0; right:0; bottom:8px; text-align:center;
    font-family:ui-monospace,monospace; font-size:13px; color:#e8dcc0; }
  .painel { margin-top:20px; background:linear-gradient(180deg,#16280f,#101f0b);
    border:1px solid #4f7a3a; border-radius:14px; padding:16px 18px; box-shadow:0 10px 30px #000a; }
  .painel h2 { margin:0 0 10px; font-size:16px; font-weight:normal; letter-spacing:2px;
    text-transform:uppercase; color:#a8d8a0; }
  label { font-size:13.5px; color:#b9d3ab; margin-right:12px; }
  select, input { background:#0b1710; color:#dcead2; border:1px solid #4f7a3a; border-radius:5px;
    padding:5px 7px; font-family:ui-monospace,monospace; }
  button { font-family:inherit; cursor:pointer; border-radius:6px; border:1.5px solid #6fa354;
    background:linear-gradient(180deg,#33551f,#233d14); color:#e2f4d2; padding:7px 14px; font-size:14px; }
  button.principal { background:linear-gradient(180deg,#8fd14f,#5d9c2e); color:#12240a; font-weight:bold; }
  input[type=range] { width:100%; margin:14px 0 4px; accent-color:#8fd14f; }
  .leitura { font-family:ui-monospace,monospace; font-size:13.5px; color:#cdeeb8; min-height:22px; }
  .campeao { font-family:ui-monospace,monospace; font-size:13px; color:#9dbb92; margin-top:6px; }
  .erro { color:#f0a08a; font-family:ui-monospace,monospace; font-size:13px; }
  .rodape { margin-top:20px; font-size:13px; color:#7fa884; font-style:italic; }
  @media (max-width:760px){ .selo{display:none} .terrario{height:360px} }
</style>
</head>
<body>
<div class="sala">
  <div class="selo">CRIATURAS DIGITAIS SIMULADAS · MODELO DE BRINQUEDO</div>
  <div class="placa">
    <h1>🫙 ARA 928 — Vida Artificial</h1>
    <p>Um terrário de vidro onde criaturinhas pixeladas evoluem (127.0.0.1:9280)</p>
  </div>

  <div class="terrario" id="terrario">
    <div class="sol"></div>
    <div class="planta" style="left:5%">🌿</div>
    <div class="planta" style="left:82%; font-size:56px">🌱</div>
    <div class="planta" style="left:64%; font-size:34px">🍄</div>
    <div class="pedra" style="left:24%; width:64px; height:34px"></div>
    <div class="pedra" style="left:72%; width:44px; height:24px"></div>
    <div id="criaturas"></div>
    <div class="chao-info" id="chao-info">geração 0</div>
  </div>

  <section class="painel">
    <h2>Laboratório de evolução</h2>
    <label>Ambiente
      <select id="ambiente">
        <option>floresta</option><option>deserto</option>
        <option>tundra</option><option>oceano</option>
      </select>
    </label>
    <label>População <input id="populacao" type="number" value="60" min="4" max="500" style="width:72px"></label>
    <label>Gerações <input id="geracoes" type="number" value="40" min="1" max="500" style="width:72px"></label>
    <label>Seed <input id="seed" type="number" value="42" style="width:70px"></label>
    <button class="principal" id="evoluir">▶ evoluir</button>
    <button id="reproduzir">⏵ reproduzir gerações</button>
    <input type="range" id="linha-tempo" min="0" max="40" value="40">
    <div class="leitura" id="leitura"></div>
    <div class="campeao" id="campeao"></div>
    <div class="erro" id="erro"></div>
  </section>
  <p class="rodape">Algoritmo genético de verdade (torneio, cruzamento, mutação, elitismo),
  criaturas de mentirinha: cor = camuflagem, tamanho = tamanho, olhos = visão.
  Nenhum dado sai desta máquina.</p>
</div>
<script>
const $ = id => document.getElementById(id);
let resultado = null, timer = null;
// Posições fixas pseudoaleatórias para as criaturinhas no terrário.
function posicao(i) {
  let x = Math.sin(i * 127.1) * 43758.5453; x -= Math.floor(x);
  let y = Math.sin(i * 311.7) * 12543.123; y -= Math.floor(y);
  return { left: 7 + x * 86, bottom: 23 + y * 15 };
}
function desenharCriatura(g) {
  // Pixel art 8x7 desenhada num canvas: corpo, olhos, perninhas.
  const c = document.createElement("canvas"); c.width = 8; c.height = 7;
  const ctx = c.getContext("2d");
  const camuflagem = g[4];
  const cor = "hsl(" + (95 + camuflagem * 45) + " " + (38 + (1 - camuflagem) * 40) + "% " +
              (30 + (1 - camuflagem) * 22) + "%)";
  ctx.fillStyle = cor;
  ctx.fillRect(1, 1, 6, 4); ctx.fillRect(2, 0, 4, 1);          // corpo
  ctx.fillRect(1, 5, 1, 2); ctx.fillRect(6, 5, 1, 2);          // pernas
  if (g[0] > 0.6) { ctx.fillRect(3, 5, 1, 2); ctx.fillRect(4, 5, 1, 2); }
  ctx.fillStyle = "#fff";
  const olho = g[3] > 0.65 ? 2 : 1;                            // visão = olho grande
  ctx.fillRect(2, 2, olho, olho); ctx.fillRect(5, 2, olho, olho);
  ctx.fillStyle = "#14240f";
  ctx.fillRect(2, 2, 1, 1); ctx.fillRect(5, 2, 1, 1);
  const escala = 3 + g[1] * 6;                                 // tamanho
  c.style.width = (8 * escala) + "px"; c.style.height = (7 * escala) + "px";
  return c;
}
function mostrarGeracao(gen) {
  if (!resultado) return;
  const h = resultado.historico[gen];
  const fracao = gen / resultado.geracoes;
  // Interpola visualmente entre a população inicial implícita e os finalistas:
  // perto do fim, as criaturas já são os finalistas reais da API.
  const caixa = $("criaturas"); caixa.innerHTML = "";
  resultado.finalistas.slice(0, 36).forEach((criatura, i) => {
    const g = criatura.genoma.map((v, j) =>
      h.tracosMedios[j] + (v - h.tracosMedios[j]) * Math.min(1, fracao + 0.25));
    const div = document.createElement("div"); div.className = "criatura";
    const p = posicao(i);
    div.style.left = p.left + "%"; div.style.bottom = p.bottom + "%";
    div.title = "fitness " + criatura.fitness.toFixed(3);
    div.appendChild(desenharCriatura(g));
    caixa.appendChild(div);
  });
  $("chao-info").textContent = "geração " + gen + " de " + resultado.geracoes +
    " · ambiente " + resultado.ambiente;
  $("leitura").textContent = "geração " + gen + ": melhor " + h.melhor.toFixed(3) +
    " · média " + h.media.toFixed(3) + " · diversidade " + h.diversidade.toFixed(3);
}
async function evoluir() {
  $("erro").textContent = "";
  const resp = await fetch("/api/evoluir", { method: "POST",
    headers: {"Content-Type": "application/json"},
    body: JSON.stringify({ ambiente: $("ambiente").value,
      populacao: +$("populacao").value, geracoes: +$("geracoes").value,
      seed: +$("seed").value }) });
  const dados = await resp.json();
  if (!resp.ok) { $("erro").textContent = dados.erro || "erro"; return; }
  resultado = dados;
  const linha = $("linha-tempo");
  linha.max = dados.geracoes; linha.value = dados.geracoes;
  const nomes = ["velocidade", "tamanho", "metabolismo", "visão", "camuflagem"];
  $("campeao").textContent = "🏆 campeão (fitness " + dados.campeao.fitness.toFixed(3) + "): " +
    dados.campeao.genoma.map((v, i) => nomes[i] + " " + v.toFixed(2)).join(" · ");
  mostrarGeracao(dados.geracoes);
}
$("evoluir").onclick = evoluir;
$("ambiente").onchange = evoluir;
$("linha-tempo").oninput = e => mostrarGeracao(+e.target.value);
$("reproduzir").onclick = () => {
  if (!resultado) return;
  clearInterval(timer);
  let gen = 0;
  timer = setInterval(() => {
    $("linha-tempo").value = gen;
    mostrarGeracao(gen);
    if (++gen > resultado.geracoes) clearInterval(timer);
  }, 160);
};
evoluir();
</script>
</body>
</html>
`
