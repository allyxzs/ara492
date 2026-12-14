package main

// paginaQuadro é o quadro-negro da academia antiga: moldura de madeira,
// giz branco/amarelo/rosa, séries riscadas ao completar e anilhas de
// ferro desenhadas em SVG para montar a carga. Sem fontes nem CDN
// externos — tudo desenhado à mão, funciona offline.
const paginaQuadro = `<!DOCTYPE html>
<html lang="pt-BR">
<head>
<meta charset="utf-8">
<meta name="viewport" content="width=device-width, initial-scale=1">
<title>492 Treino — quadro-negro da academia</title>
<style>
  * { box-sizing: border-box; }
  body {
    margin: 0; padding: 18px 14px 30px;
    background:
      repeating-linear-gradient(90deg, #4a3826 0 90px, #43321f 90px 180px),
      #43321f;
    font-family: "Segoe Print", "Bradley Hand", "Comic Sans MS", cursive;
    color: #f4f1e6;
  }
  .moldura {
    max-width: 1180px; margin: 0 auto; padding: 16px 16px 8px;
    background: linear-gradient(160deg, #8a6238, #6b4a2f 45%, #7d5833);
    border-radius: 6px;
    box-shadow: 0 18px 44px rgba(0,0,0,.55), inset 0 2px 0 rgba(255,230,190,.35), inset 0 -3px 0 rgba(0,0,0,.35);
  }
  .quadro {
    position: relative; border-radius: 3px; padding: 22px 26px 16px;
    background:
      radial-gradient(ellipse 340px 60px at 18% 12%, rgba(255,255,255,.07), transparent 70%),
      radial-gradient(ellipse 420px 80px at 82% 30%, rgba(255,255,255,.05), transparent 70%),
      radial-gradient(ellipse 300px 54px at 55% 88%, rgba(255,255,255,.06), transparent 70%),
      repeating-linear-gradient(0deg, rgba(255,255,255,.012) 0 3px, transparent 3px 6px),
      linear-gradient(165deg, #27382f, #1f2d26 55%, #24352c);
    box-shadow: inset 0 0 60px rgba(0,0,0,.45);
  }
  h1 {
    margin: 0; font-size: clamp(30px, 4.6vw, 46px); font-weight: 700;
    letter-spacing: .5px; transform: rotate(-.6deg);
    text-shadow: 0 0 1px #fff, 1px 1px 0 rgba(255,255,255,.25);
  }
  h1 .num { color: #f2d16b; }
  .sub { margin: 2px 0 0 4px; color: #cfd8c9; font-size: 16px; transform: rotate(-.3deg); }
  .risco { height: 3px; margin: 12px 0 16px; border-radius: 2px;
    background: linear-gradient(90deg, rgba(244,241,230,.85), rgba(244,241,230,.25) 70%, transparent); }
  .colunas { display: grid; grid-template-columns: 1.05fr .95fr; gap: 30px; }
  @media (max-width: 860px) { .colunas { grid-template-columns: 1fr; } }
  h2 { margin: 4px 0 10px; font-size: 22px; color: #f2d16b; transform: rotate(-.4deg); }
  h2.rosa { color: #f0a8b8; } h2.menta { color: #a8d8b9; }
  .mono { font-family: "DejaVu Sans Mono", Consolas, monospace; }
  .treino { margin-bottom: 14px; }
  .treino .cab { font-size: 18px; }
  .treino .cab .data { color: #aebba8; font-size: 14px; }
  .series { display: flex; flex-wrap: wrap; gap: 8px; margin-top: 6px; }
  button.serie {
    font: inherit; font-size: 16px; cursor: pointer; color: #f4f1e6;
    background: transparent; border: 2px dashed rgba(244,241,230,.55);
    border-radius: 255px 15px 225px 15px/15px 225px 15px 255px;
    padding: 3px 14px 5px; transition: transform .08s;
  }
  button.serie:hover { transform: rotate(-1deg) scale(1.04); border-color: #f2d16b; }
  button.serie.feita {
    color: #9fb3a4; border-color: rgba(168,216,185,.5);
    text-decoration: line-through; text-decoration-thickness: 3px;
    text-decoration-color: #a8d8b9;
  }
  .dica { color: #aebba8; font-size: 14px; margin-top: 2px; }
  form.anotar { margin-top: 16px; padding-top: 12px; border-top: 2px dashed rgba(244,241,230,.3); }
  form.anotar label { font-size: 15px; color: #cfd8c9; display: block; margin-bottom: 8px; }
  form.anotar input, form.anotar select {
    font: inherit; font-size: 16px; color: #f4f1e6; background: rgba(0,0,0,.22);
    border: none; border-bottom: 2px solid rgba(244,241,230,.6);
    padding: 2px 6px; width: 100%; outline: none; border-radius: 2px 2px 0 0;
  }
  form.anotar input:focus, form.anotar select:focus { border-bottom-color: #f2d16b; }
  form.anotar select option { color: #22302a; }
  .linha-form { display: grid; grid-template-columns: 1.4fr .8fr .7fr .8fr; gap: 12px; }
  @media (max-width: 560px) { .linha-form { grid-template-columns: 1fr 1fr; } }
  button.giz {
    font: inherit; font-size: 17px; cursor: pointer; margin-top: 6px;
    color: #22302a; background: #f4f1e6; border: none; padding: 6px 20px 8px;
    border-radius: 255px 15px 225px 15px/15px 225px 15px 255px;
    box-shadow: 2px 3px 0 rgba(0,0,0,.35);
  }
  button.giz:hover { background: #f2d16b; transform: rotate(-.6deg); }
  .anilhas-botoes { display: flex; flex-wrap: wrap; gap: 8px; margin: 8px 0 4px; }
  button.anilha {
    font: inherit; cursor: pointer; border-radius: 50%; color: #e8e4d8;
    background: radial-gradient(circle at 38% 34%, #555c60, #2c3134 68%, #1d2124);
    border: 2px solid #121517; box-shadow: inset 0 0 0 3px rgba(255,255,255,.08), 2px 3px 5px rgba(0,0,0,.5);
    display: flex; align-items: center; justify-content: center;
  }
  button.anilha:hover { transform: translateY(-2px); }
  .barra-wrap { margin: 6px 0 2px; }
  .total-barra { font-size: 19px; color: #f2d16b; }
  table { border-collapse: collapse; width: 100%; font-size: 15px; }
  th, td { text-align: right; padding: 3px 6px; border-bottom: 1px dashed rgba(244,241,230,.25); }
  th { color: #aebba8; font-weight: 400; font-size: 13px; }
  td:first-child, th:first-child { text-align: left; }
  .sobe { color: #a8d8b9; } .desce { color: #f0a8b8; }
  .resumo { font-size: 17px; line-height: 1.55; }
  .resumo b { color: #f2d16b; font-weight: 700; }
  .abas { display: flex; flex-wrap: wrap; gap: 6px; margin-bottom: 6px; }
  button.aba {
    font: inherit; font-size: 15px; cursor: pointer; color: #cfd8c9;
    background: transparent; border: none; border-bottom: 2px dashed transparent; padding: 2px 8px;
  }
  button.aba.ativa { color: #f2d16b; border-bottom-color: #f2d16b; }
  .erro { color: #f0a8b8; min-height: 22px; font-size: 15px; }
  .bandeja {
    margin-top: 10px; height: 26px; border-radius: 3px; position: relative;
    background: linear-gradient(180deg, #7d5833, #5d4126);
    box-shadow: inset 0 3px 0 rgba(255,230,190,.3), 0 4px 8px rgba(0,0,0,.4);
  }
  .giz-pau { position: absolute; top: 6px; width: 54px; height: 9px; border-radius: 5px;
    box-shadow: 1px 2px 3px rgba(0,0,0,.45); }
  .apagador { position: absolute; top: 2px; right: 46px; width: 86px; height: 20px;
    background: linear-gradient(180deg, #a97c50, #8a6238); border-radius: 3px;
    box-shadow: 0 3px 0 #3c3c3c, 2px 4px 6px rgba(0,0,0,.5); transform: rotate(-2deg); }
  footer { max-width: 1180px; margin: 12px auto 0; color: #d8c9ae; font-size: 14px; text-align: center; }
</style>
</head>
<body>
<div class="moldura">
  <div class="quadro">
    <h1><span class="num">492</span> Treino</h1>
    <p class="sub">o quadro-negro da academia — séries, carga, progressão e 1RM, tudo a giz e só nesta máquina</p>
    <div class="risco"></div>
    <div class="colunas">
      <section>
        <h2>Treino da semana ✎</h2>
        <p class="dica">clique numa série para riscar quando completar</p>
        <div id="treinos"></div>
        <form class="anotar" id="form-anotar">
          <h2 class="rosa">Anotar série nova</h2>
          <div class="linha-form">
            <label>exercício
              <input id="f-exercicio" list="lista-ex" value="Supino reto" required>
              <datalist id="lista-ex">
                <option value="Supino reto"></option><option value="Agachamento"></option>
                <option value="Levantamento terra"></option><option value="Desenvolvimento"></option>
                <option value="Barra fixa"></option><option value="Remada curvada"></option>
              </datalist>
            </label>
            <label>data <input id="f-data" type="date" value="2026-12-14" required></label>
            <label>reps <input id="f-reps" type="number" min="1" max="100" value="8" required></label>
            <label>carga (kg) <input id="f-kg" type="number" min="0" max="1000" step="0.5" value="60" required></label>
          </div>
          <button class="giz" type="submit">escrever no quadro</button>
          <span class="erro" id="erro"></span>
        </form>
        <h2 class="menta" style="margin-top:18px">Monte a barra</h2>
        <p class="dica">clique nas anilhas para pendurar o par na barra de 20 kg</p>
        <div class="anilhas-botoes" id="anilhas-botoes"></div>
        <div class="barra-wrap" id="barra"></div>
        <div><span class="total-barra" id="total-barra"></span>
          <button class="giz" id="usar-carga" type="button">usar como carga</button>
          <button class="giz" id="limpar-barra" type="button">tirar tudo</button></div>
      </section>
      <section>
        <h2 class="menta">Resumo a giz</h2>
        <div class="resumo" id="resumo"></div>
        <h2 style="margin-top:18px">Progressão por exercício</h2>
        <div id="tabela"></div>
        <h2 class="rosa" style="margin-top:18px">1RM estimado, semana a semana</h2>
        <div class="abas" id="abas"></div>
        <div id="grafico"></div>
        <h2 style="margin-top:14px">Volume semanal (kg)</h2>
        <div id="semanas"></div>
      </section>
    </div>
  </div>
  <div class="bandeja">
    <div class="giz-pau" style="left:38px;background:#f4f1e6;transform:rotate(-3deg)"></div>
    <div class="giz-pau" style="left:112px;background:#f2d16b;transform:rotate(2deg)"></div>
    <div class="giz-pau" style="left:186px;background:#f0a8b8;transform:rotate(-1deg)"></div>
    <div class="apagador"></div>
  </div>
</div>
<footer>492 Treino · 127.0.0.1:4920 · nenhum dado sai desta máquina · 1RM por Epley (conferido com Brzycki)</footer>
<script>
"use strict";
var registros = [];
var feitas = {};
var anilhasNaBarra = [];
var exercicioGrafico = "Supino reto";
var DENOM = [25, 20, 15, 10, 5, 2.5, 1.25];

function fmt(v, casas) { return Number(v).toFixed(casas === undefined ? 1 : casas).replace(".", ","); }
function esc(s) { return String(s).replace(/&/g, "&amp;").replace(/</g, "&lt;"); }

function desenharTreinos() {
  var ordenados = registros.slice().sort(function (a, b) { return a.data < b.data ? 1 : -1; });
  var ultimaSemana = ordenados.length ? ordenados[0].data : "";
  var corte = new Date(ultimaSemana + "T12:00:00");
  corte.setDate(corte.getDate() - 6);
  var html = "";
  ordenados.forEach(function (r, ri) {
    if (new Date(r.data + "T12:00:00") < corte) { return; }
    html += '<div class="treino"><div class="cab">' + esc(r.exercicio) +
      ' <span class="data mono">' + r.data.split("-").reverse().join("/") + "</span></div>" +
      '<div class="series">';
    r.series.forEach(function (s, si) {
      var chave = r.data + "|" + r.exercicio + "|" + si + "|" + s.reps + "x" + s.kg;
      var cls = feitas[chave] ? "serie feita" : "serie";
      html += '<button type="button" class="' + cls + '" data-chave="' + esc(chave) + '">' +
        s.reps + " × " + fmt(s.kg) + " kg</button>";
    });
    html += "</div></div>";
  });
  document.getElementById("treinos").innerHTML = html || "<p>quadro limpo — anote a primeira série</p>";
  var botoes = document.querySelectorAll("button.serie");
  for (var i = 0; i < botoes.length; i++) {
    botoes[i].addEventListener("click", function () {
      var c = this.getAttribute("data-chave");
      feitas[c] = !feitas[c];
      this.classList.toggle("feita", !!feitas[c]);
    });
  }
}

function desenharResumo(a) {
  var t = a.totais;
  document.getElementById("resumo").innerHTML =
    "<b>" + t.sessoes + "</b> sessões · <b>" + t.series + "</b> séries · <b>" + t.reps + "</b> reps<br>" +
    "volume total <b>" + fmt(t.volume_kg, 0) + " kg</b> · média <b>" + fmt(a.volume_medio_semana_kg, 0) + " kg/semana</b><br>" +
    "maior carga <b>" + fmt(a.maior_carga.kg) + " kg</b> (" + esc(a.maior_carga.exercicio) + ") · " +
    "maior 1RM <b>" + fmt(a.maior_1rm.valor) + " kg</b> (" + esc(a.maior_1rm.exercicio) + ")<br>" +
    "zonas: até 60% <b>" + a.zonas_intensidade.ate_60_pct + "</b> · 60–75% <b>" + a.zonas_intensidade.de_60_a_75_pct +
    "</b> · 75–85% <b>" + a.zonas_intensidade.de_75_a_85_pct + "</b> · +85% <b>" + a.zonas_intensidade.acima_85_pct + "</b> séries";
  var html = "<table><tr><th>exercício</th><th>volume</th><th>1RM</th><th>progresso</th><th>próxima</th></tr>";
  a.exercicios.forEach(function (ex) {
    var cls = ex.progresso_pct >= 0 ? "sobe" : "desce";
    html += "<tr><td>" + esc(ex.exercicio) + (ex.plato ? " (platô)" : "") + "</td>" +
      '<td class="mono">' + fmt(ex.volume_kg, 0) + "</td>" +
      '<td class="mono">' + fmt(ex.melhor_1rm_kg) + "</td>" +
      '<td class="mono ' + cls + '">' + (ex.progresso_pct >= 0 ? "+" : "") + fmt(ex.progresso_pct) + "%</td>" +
      '<td class="mono">' + fmt(ex.sugestao_kg) + " kg</td></tr>";
  });
  document.getElementById("tabela").innerHTML = html + "</table>";
  desenharAbas(a);
  desenharGrafico();
  desenharSemanas(a);
}

function desenharAbas(a) {
  var html = "";
  a.exercicios.forEach(function (ex) {
    html += '<button type="button" class="aba' + (ex.exercicio === exercicioGrafico ? " ativa" : "") +
      '" data-ex="' + esc(ex.exercicio) + '">' + esc(ex.exercicio) + "</button>";
  });
  document.getElementById("abas").innerHTML = html;
  var abas = document.querySelectorAll("button.aba");
  for (var i = 0; i < abas.length; i++) {
    abas[i].addEventListener("click", function () {
      exercicioGrafico = this.getAttribute("data-ex");
      var todas = document.querySelectorAll("button.aba");
      for (var j = 0; j < todas.length; j++) { todas[j].classList.remove("ativa"); }
      this.classList.add("ativa");
      desenharGrafico();
    });
  }
}

function umRM(kg, reps) { return reps === 1 ? kg : kg * (1 + reps / 30); }

function desenharGrafico() {
  var pontos = [];
  registros.slice().sort(function (a, b) { return a.data < b.data ? -1 : 1; }).forEach(function (r) {
    if (r.exercicio !== exercicioGrafico) { return; }
    var melhor = 0;
    r.series.forEach(function (s) { melhor = Math.max(melhor, umRM(s.kg, s.reps)); });
    if (melhor > 0) { pontos.push({ data: r.data, v: melhor }); }
  });
  if (!pontos.length) { document.getElementById("grafico").innerHTML = "<p class='dica'>sem carga registrada</p>"; return; }
  var W = 520, H = 190, x0 = 46, x1 = 500, yTop = 26, yBase = 156;
  var vs = pontos.map(function (p) { return p.v; });
  var mn = Math.min.apply(null, vs), mx = Math.max.apply(null, vs);
  var folga = Math.max(2, (mx - mn) * 0.25); mn -= folga; mx += folga;
  function X(i) { return pontos.length === 1 ? (x0 + x1) / 2 : x0 + (x1 - x0) * i / (pontos.length - 1); }
  function Y(v) { return yBase - (yBase - yTop) * (v - mn) / (mx - mn); }
  var svg = '<svg viewBox="0 0 ' + W + " " + H + '" width="100%" role="img" aria-label="1RM de ' + esc(exercicioGrafico) + '">';
  for (var g = 0; g <= 3; g++) {
    var y = yBase - (yBase - yTop) * g / 3;
    svg += '<line x1="' + x0 + '" y1="' + y + '" x2="' + x1 + '" y2="' + y + '" stroke="#fff" stroke-opacity=".16" stroke-dasharray="5 6"/>';
  }
  var pts = pontos.map(function (p, i) { return X(i).toFixed(1) + "," + Y(p.v).toFixed(1); }).join(" ");
  svg += '<polyline points="' + pts + '" fill="none" stroke="#f2d16b" stroke-width="3" stroke-linecap="round"/>';
  pontos.forEach(function (p, i) {
    svg += '<circle cx="' + X(i) + '" cy="' + Y(p.v) + '" r="4.5" fill="#22302a" stroke="#f2d16b" stroke-width="2.6"/>' +
      '<text x="' + X(i) + '" y="' + (Y(p.v) - 11) + '" text-anchor="middle" font-family="monospace" font-size="12" fill="#f2d16b">' + fmt(p.v) + "</text>" +
      '<text x="' + X(i) + '" y="' + (yBase + 20) + '" text-anchor="middle" font-family="monospace" font-size="10.5" fill="#aebba8">' +
      p.data.slice(8) + "/" + p.data.slice(5, 7) + "</text>";
  });
  document.getElementById("grafico").innerHTML = svg + "</svg>";
}

function desenharSemanas(a) {
  var max = 0;
  a.semanas.forEach(function (s) { max = Math.max(max, s.volume_kg); });
  var W = 520, H = 170, x0 = 30, x1 = 505, yTop = 30, yBase = 132;
  var passo = (x1 - x0) / Math.max(1, a.semanas.length);
  var svg = '<svg viewBox="0 0 ' + W + " " + H + '" width="100%" role="img" aria-label="volume semanal">';
  a.semanas.forEach(function (s, i) {
    var h = max ? (yBase - yTop) * s.volume_kg / max : 0;
    var x = x0 + passo * i + passo * 0.2, w = passo * 0.6;
    svg += '<rect x="' + x + '" y="' + (yBase - h) + '" width="' + w + '" height="' + h +
      '" fill="none" stroke="#f4f1e6" stroke-width="2.2"/>' +
      '<text x="' + (x + w / 2) + '" y="' + (yBase - h - 7) + '" text-anchor="middle" font-family="monospace" font-size="11.5" fill="#f4f1e6">' + fmt(s.volume_kg, 0) + "</text>" +
      '<text x="' + (x + w / 2) + '" y="' + (yBase + 19) + '" text-anchor="middle" font-family="monospace" font-size="10.5" fill="#aebba8">' + s.semana.slice(5) + "</text>";
  });
  document.getElementById("semanas").innerHTML = svg + "</svg>";
}

function totalBarra() {
  var soma = 20;
  anilhasNaBarra.forEach(function (p) { soma += 2 * p; });
  return soma;
}

function desenharBarra() {
  var ordenadas = anilhasNaBarra.slice().sort(function (a, b) { return b - a; });
  var cx = 260, cy = 62;
  var svg = '<svg viewBox="0 0 520 124" width="100%" role="img" aria-label="barra montada">';
  svg += '<rect x="30" y="' + (cy - 4) + '" width="460" height="8" rx="4" fill="#9aa2a6"/>';
  svg += '<rect x="150" y="' + (cy - 9) + '" width="220" height="18" fill="none" stroke="#cfd8c9" stroke-opacity=".35" stroke-dasharray="3 5"/>';
  function lado(dir) {
    var x = cx + dir * 118;
    ordenadas.forEach(function (p) {
      var alt = 34 + p * 2.6, larg = 9 + p * 0.55;
      var rx = dir > 0 ? x : x - larg;
      svg += '<rect x="' + rx.toFixed(1) + '" y="' + (cy - alt / 2).toFixed(1) + '" width="' + larg.toFixed(1) +
        '" height="' + alt.toFixed(1) + '" rx="3" fill="#2c3134" stroke="#121517" stroke-width="2"/>' +
        '<text x="' + (rx + larg / 2).toFixed(1) + '" y="' + (cy + 4) + '" text-anchor="middle" font-family="monospace" font-size="9" fill="#e8e4d8" transform="rotate(-90 ' +
        (rx + larg / 2).toFixed(1) + " " + cy + ')">' + fmt(p, p % 1 ? 2 : 0) + "</text>";
      x += dir * (larg + 3);
    });
    svg += '<rect x="' + (dir > 0 ? x : x - 10) + '" y="' + (cy - 15) + '" width="10" height="30" rx="2" fill="#6e767b"/>';
  }
  lado(-1); lado(1);
  document.getElementById("barra").innerHTML = svg + "</svg>";
  document.getElementById("total-barra").textContent = "barra: " + fmt(totalBarra(), totalBarra() % 1 ? 1 : 0) + " kg";
}

function montarAnilhas() {
  var html = "";
  DENOM.forEach(function (p) {
    var d = Math.round(38 + p * 1.7);
    html += '<button type="button" class="anilha" data-p="' + p + '" style="width:' + d + "px;height:" + d +
      'px;font-size:' + (p >= 10 ? 15 : 12) + 'px" title="pendurar par de ' + fmt(p, p % 1 ? 2 : 0) + ' kg">' +
      fmt(p, p % 1 ? 2 : 0) + "</button>";
  });
  document.getElementById("anilhas-botoes").innerHTML = html;
  var bs = document.querySelectorAll("button.anilha");
  for (var i = 0; i < bs.length; i++) {
    bs[i].addEventListener("click", function () {
      anilhasNaBarra.push(parseFloat(this.getAttribute("data-p")));
      desenharBarra();
    });
  }
}

function analisar() {
  return fetch("/api/analise", {
    method: "POST", headers: { "Content-Type": "application/json" },
    body: JSON.stringify({ registros: registros })
  }).then(function (r) { return r.json(); }).then(function (j) {
    if (!j.ok) { throw new Error(j.erro || "erro"); }
    desenharTreinos();
    desenharResumo(j.analise);
  });
}

document.getElementById("form-anotar").addEventListener("submit", function (ev) {
  ev.preventDefault();
  var ex = document.getElementById("f-exercicio").value.trim();
  var data = document.getElementById("f-data").value;
  var reps = parseInt(document.getElementById("f-reps").value, 10);
  var kg = parseFloat(document.getElementById("f-kg").value);
  var existente = null;
  registros.forEach(function (r) { if (r.data === data && r.exercicio === ex) { existente = r; } });
  if (existente) { existente.series.push({ reps: reps, kg: kg }); }
  else { registros.push({ data: data, exercicio: ex, series: [{ reps: reps, kg: kg }] }); }
  document.getElementById("erro").textContent = "";
  analisar().catch(function (e) { document.getElementById("erro").textContent = e.message; });
});
document.getElementById("usar-carga").addEventListener("click", function () {
  document.getElementById("f-kg").value = totalBarra();
});
document.getElementById("limpar-barra").addEventListener("click", function () {
  anilhasNaBarra = [];
  desenharBarra();
});

montarAnilhas();
anilhasNaBarra = [20, 10];
desenharBarra();
fetch("/api/demo").then(function (r) { return r.json(); }).then(function (j) {
  registros = j.registros;
  desenharTreinos();
  desenharResumo(j.analise);
}).catch(function (e) {
  document.getElementById("erro").textContent = "não consegui ler o quadro: " + e.message;
});
</script>
</body>
</html>
`
