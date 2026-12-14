# Changelog

## 1.0.0 — 2026-12-14

- Primeira versão do 492 Treino: registro local de treino com séries,
  carga, volume (tonelagem), 1RM estimado (Epley e Brzycki), progressão
  por exercício (percentual e kg/semana por regressão), detecção de
  platô, sugestão de próxima carga por progressão dupla, volume semanal
  ISO, volume por grupo muscular, recordes e zonas de intensidade.
- CLI em português: `demo`, `analise <arquivo.json>`, `grafico`, `serve`, `help`.
- Quadro-negro web local em `127.0.0.1:4920`: treino escrito a giz,
  séries riscadas ao completar, anilhas de ferro em SVG para montar a
  barra, anotação de séries novas e gráficos de giz (1RM e volume semanal).
- API JSON: `GET /api/saude`, `GET /api/demo`, `POST /api/analise`
  (200/400/404/405).
- Só biblioteca padrão do Go; nenhum dado sai da máquina.
