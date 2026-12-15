# Changelog

## 1.0.0 — 2026-12-15

- Primeira versão do ARA 928 — Vida Artificial.
- Algoritmo genético local (só stdlib do Go): genomas de 5 traços,
  seleção por torneio, cruzamento uniforme, mutação gaussiana e elitismo.
- Quatro ambientes declarados (floresta, deserto, tundra, oceano) com
  ideais e custos explícitos; evolução determinística com seed fixa.
- CLI (`demo`, `evoluir`, `ambientes`, `grafico`, `serve`) e interface
  web em 127.0.0.1:9280: terrário de vidro com criaturinhas pixeladas.
