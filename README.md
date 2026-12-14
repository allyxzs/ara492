<p align="center"><img src="assets/logo.svg" width="150" alt="Logo do 492 Treino: halter desenhado a giz num quadro-negro"></p>

# 492 Treino

**Escreva a giz. Risque a série. Suba a anilha.**

![Demo do 492 Treino: quadro-negro com as séries riscadas, os números da demo escritos a giz e a barra sendo montada](assets/demo.gif)

Registro local de treino de força — séries, carga, volume (tonelagem),
progressão, 1RM estimado e volume semanal — apresentado como o
quadro-negro de uma academia antiga: treino escrito a giz, série riscada
ao completar e anilhas de ferro para montar a barra. É o agente **492**
da família ARA de ferramentas de dev locais e privadas: roda só na sua
máquina, em português, sem conta e sem mandar dado nenhum para a nuvem.

![Print do quadro com a demo de 6 semanas](assets/print.png)

## O que ele calcula

- **Volume (tonelagem)** por exercício, grupo muscular, sessão e semana
  ISO (segunda a domingo), com média semanal.
- **1RM estimado** pela fórmula de Epley — `kg × (1 + reps/30)` —
  conferido com a de Brzycki — `kg × 36/(37 − reps)`.
- **Progressão** por exercício: percentual entre a primeira e a última
  sessão e inclinação em kg/semana por regressão linear do 1RM.
- **Platô**: últimas 3 sessões com variação de 1RM abaixo de 1%.
- **Próxima carga** por progressão dupla simples: todas as séries com
  12+ reps → sobe 2,5 kg (5 kg acima de 100 kg); senão mantém e busca reps.
- **Recordes**: maior carga, maior 1RM estimado e maior volume numa sessão.
- **Zonas de intensidade**: séries até 60%, 60–75%, 75–85% e acima de
  85% do melhor 1RM do exercício.
- **Grupos musculares** de um catálogo embutido (supino → peito,
  agachamento → pernas, terra → posterior…), com campo `grupo` opcional
  para sobrescrever. Exercício só com peso corporal entra com `kg: 0`.

## Demo (valores conferidos)

`go run . demo` analisa um diário fixo de 6 semanas (02/11 a 11/12/2026:
supino e desenvolvimento na segunda, agachamento na quarta, levantamento
terra na sexta). A saída é determinística — não depende de relógio, git
nem da data dos arquivos:

```text
492 Treino — demo (diário fixo de 6 semanas, 02/11 a 11/12/2026)
Quadro do treino · 2026-11-02 a 2026-12-11
18 sessões · 24 registros · 72 séries · 494 reps · volume total 34700.0 kg

Exercícios (por volume):
  Levantamento terra   posterior  6 sessões · volume 10737.5 kg · carga máx 130.0 kg · 1RM 151.7 kg (Brzycki 146.3) · progresso +14.9% (+3.90 kg/sem)
  Agachamento          pernas     6 sessões · volume 10462.5 kg · carga máx 100.0 kg · 1RM 116.7 kg (Brzycki 112.5) · progresso +15.1% (+2.82 kg/sem)
  Supino reto          peito      6 sessões · volume  8097.5 kg · carga máx  72.5 kg · 1RM  87.0 kg (Brzycki 84.2) · progresso +14.5% (+2.21 kg/sem)
  Desenvolvimento      ombros     6 sessões · volume  5402.5 kg · carga máx  37.5 kg · 1RM  47.5 kg (Brzycki 46.6) · progresso +18.8% (+1.59 kg/sem)

Volume semanal:
  2026-W45 (desde 2026-11-02) · 3 sessões · 12 séries · 91 reps · 5980.0 kg
  ...
  2026-W50 (desde 2026-12-07) · 3 sessões · 12 séries · 69 reps · 5415.0 kg
  média semanal: 5783.3 kg

Recordes: maior carga 130.0 kg (Levantamento terra, 5 reps, 2026-12-11) · maior 1RM estimado 151.7 kg (Levantamento terra) · maior volume numa sessão 2357.5 kg (2026-11-23)
Zonas de intensidade (séries): até 60% do 1RM: 0 · 60–75%: 33 · 75–85%: 33 · acima de 85%: 6
```

Repare na troca clássica de um bloco de força: o volume semanal **cai**
(de 5980 para 5415 kg) enquanto o 1RM de todos os exercícios **sobe**
(+14,5% a +18,8%) — menos repetições, mais carga.

![Gráfico de giz: volume semanal em barras e 1RM do supino em linha amarela](assets/grafico.svg)

O gráfico acima é gerado pelo próprio código (`go run . grafico`) e o CI
o confere byte a byte contra o arquivo versionado.

## Como rodar

Requer Go 1.22+ (só biblioteca padrão, zero dependências).

```bash
go run . demo                     # demo determinística de 6 semanas
go run . serve                    # quadro web em http://127.0.0.1:4920
go run . analise exemplos/treino.json
go run . grafico                  # regenera assets/grafico.svg
go run . help
# ou: ./ara492.sh demo   ·   make test   ·   make serve
```

### Seu diário em JSON

```json
{"registros": [
  {"data": "2026-12-07", "exercicio": "Supino reto",
   "series": [{"reps": 8, "kg": 70}, {"reps": 8, "kg": 70}, {"reps": 7, "kg": 70}]},
  {"data": "2026-12-11", "exercicio": "Barra fixa",
   "series": [{"reps": 10, "kg": 0}, {"reps": 9, "kg": 0}]}
]}
```

Uma lista solta de registros (sem o envelope `registros`) também é aceita.
Validação: data `AAAA-MM-DD`, exercício não vazio, 1–100 reps por série,
carga de 0 a 1000 kg, até 10000 registros. O exemplo em
[`exemplos/treino.json`](exemplos/treino.json) rende volume total de
**5565,0 kg**, 1RM de supino de **91,0 kg** (65 kg × 12 reps) e a sugestão
de subir para **67,5 kg** — confira com `go run . analise exemplos/treino.json`.

## O quadro web

`go run . serve` sobe o quadro-negro em **http://127.0.0.1:4920** (só
nesta máquina — nada de rede externa, fontes ou CDN; funciona offline):

- **Treino da semana a giz**: clique numa série para riscá-la ao completar.
- **Anotar série nova**: exercício, data, reps e carga; o quadro recalcula
  volume, 1RM, progressão e sugestões na hora.
- **Monte a barra**: clique nas anilhas de ferro (25 a 1,25 kg) para
  pendurar o par na barra de 20 kg desenhada em SVG e use o total como carga.
- **Resumo, tabela de progressão, 1RM semana a semana** (abas por
  exercício) e **volume semanal**, tudo desenhado a giz em SVG.

### API JSON

| Rota | Método | Resposta |
|---|---|---|
| `/` | GET | o quadro-negro (HTML) |
| `/api/saude` | GET | `{"ok":true,"agente":"492 Treino","versao":"1.0.0","porta":4920}` |
| `/api/demo` | GET | registros da demo + análise completa |
| `/api/analise` | POST | `{"registros":[...]}` → `{"ok":true,"analise":{...}}` |

Erros em JSON: **400** para JSON/registro inválido, **404** para rota
inexistente e **405** (com `Allow`) para método errado.

```bash
curl -s localhost:4920/api/saude
curl -s -X POST localhost:4920/api/analise \
  -d '{"registros":[{"data":"2026-12-07","exercicio":"Supino reto","series":[{"reps":8,"kg":70}]}]}'
```

## Testes

```bash
go vet ./... && go test ./...     # ou: make test
```

15 testes cobrindo Epley/Brzycki, volume, grupos, os valores-âncora da
demo (34700,0 kg; 1RM 151,7 kg; semanas 2026-W45 a W50), determinismo,
platô, regressão, progressão dupla, semana ISO, validação, peso
corporal, gráfico byte a byte, UI sem referências externas e a API
(200/400/404/405). O CI (`.github/workflows/ci.yml`, ubuntu-24.04) roda
vet + testes, a demo duas vezes comparando a saída, regenera o gráfico
conferindo o diff e exercita o lançador.

Os assets visuais são gerados da saída real da demo:
`python3 tools/gerar_assets.py` (Pillow) produz `assets/demo.gif` e
`assets/print.png` em 820×460.

## Estrutura

```text
main.go            CLI: demo, analise, grafico, serve, help
treino.go          núcleo: 1RM, volume, progressão, platô, sugestões, demo
grafico.go         assets/grafico.svg desenhado a giz, determinístico
server.go          servidor 127.0.0.1:4920 + API JSON
ui.go              o quadro-negro (HTML/CSS/JS/SVG à mão, offline)
treino_test.go     15 testes
exemplos/treino.json
tools/gerar_assets.py   demo.gif + print.png a partir da saída real
assets/            logo.svg, demo.gif, print.png, grafico.svg
ara492.sh          lançador
Makefile           build, test, demo, grafico, serve, assets, clean
```

## Limitações honestas

- 1RM estimado é estimativa: Epley/Brzycki erram mais conforme as reps
  sobem; acima de ~12 reps trate como ordem de grandeza, não como meta.
- A sugestão de próxima carga é uma regra simples de progressão dupla
  (alvo 8–12 reps); não conhece seu programa, fadiga, sono nem lesão.
- Platô é só "1RM parado por 3 sessões" — deload planejado também aparece assim.
- Peso corporal não entra no volume (kg 0); para barra fixa com lastro,
  anote só o lastro ou some seu peso à carga, com consistência.
- Sem persistência: o quadro web vive na memória da aba; seu diário
  durável é o arquivo JSON que você guarda onde quiser.
- Não é orientação médica nem de treino — é um caderno de giz que sabe somar.

## Licença

MIT © 2026 allyxzs — veja [LICENSE](LICENSE).
