package main

import (
	"encoding/json"
	"math"
	"net/http"
	"net/http/httptest"
	"os"
	"strings"
	"testing"
)

func perto(t *testing.T, nome string, got, want, tol float64) {
	t.Helper()
	if math.Abs(got-want) > tol {
		t.Errorf("%s: got %v, want %v (±%v)", nome, got, want, tol)
	}
}

func TestUmRMEpley(t *testing.T) {
	perto(t, "100x1", UmRMEpley(100, 1), 100, 0.001)
	perto(t, "72.5x6", UmRMEpley(72.5, 6), 87.0, 0.001)
	perto(t, "60x8", UmRMEpley(60, 8), 76.0, 0.001)
	perto(t, "0kg", UmRMEpley(0, 10), 0, 0.001)
}

func TestUmRMBrzycki(t *testing.T) {
	perto(t, "100x1", UmRMBrzycki(100, 1), 100, 0.001)
	perto(t, "130x5", UmRMBrzycki(130, 5), 146.25, 0.001)
	if UmRMBrzycki(50, 37) != 0 {
		t.Error("Brzycki com 37 reps deveria ser 0 (indefinida)")
	}
}

func TestVolumeSerie(t *testing.T) {
	perto(t, "8x60", VolumeSerie(Serie{Reps: 8, Kg: 60}), 480, 0.001)
}

func TestGrupoDe(t *testing.T) {
	if g := GrupoDe(Registro{Exercicio: "Supino reto"}); g != "peito" {
		t.Errorf("supino: %q", g)
	}
	if g := GrupoDe(Registro{Exercicio: "Exercício inventado"}); g != "outro" {
		t.Errorf("inventado: %q", g)
	}
	if g := GrupoDe(Registro{Exercicio: "Supino reto", Grupo: "Empurrar"}); g != "empurrar" {
		t.Errorf("grupo informado deveria vencer: %q", g)
	}
}

func TestDemoAncoras(t *testing.T) {
	a, err := Analisar(DemoEntrada())
	if err != nil {
		t.Fatal(err)
	}
	if a.Totais.Sessoes != 18 || a.Totais.Registros != 24 || a.Totais.Series != 72 || a.Totais.Reps != 494 {
		t.Errorf("totais: %+v", a.Totais)
	}
	perto(t, "volume total", a.Totais.VolumeKg, 34700.0, 0.001)
	perto(t, "média semanal", a.VolumeMedioSemana, 5783.3, 0.001)
	if len(a.Semanas) != 6 || a.Semanas[0].Semana != "2026-W45" || a.Semanas[5].Semana != "2026-W50" {
		t.Errorf("semanas: %+v", a.Semanas)
	}
	perto(t, "W45", a.Semanas[0].VolumeKg, 5980.0, 0.001)
	perto(t, "W50", a.Semanas[5].VolumeKg, 5415.0, 0.001)
	if a.MaiorCarga.Kg != 130 || a.MaiorCarga.Exercicio != "Levantamento terra" {
		t.Errorf("maior carga: %+v", a.MaiorCarga)
	}
	perto(t, "maior 1RM", a.MaiorUmRM.Valor, 151.7, 0.001)
	perto(t, "maior volume sessão", a.MaiorVolume.Valor, 2357.5, 0.001)
	if a.MaiorVolume.Data != "2026-11-23" {
		t.Errorf("data maior volume: %s", a.MaiorVolume.Data)
	}
	// exercícios ordenados por volume: terra, agachamento, supino, desenvolvimento
	esperado := []string{"Levantamento terra", "Agachamento", "Supino reto", "Desenvolvimento"}
	for i, nome := range esperado {
		if a.Exercicios[i].Exercicio != nome {
			t.Errorf("exercício %d: %s != %s", i, a.Exercicios[i].Exercicio, nome)
		}
	}
	supino := a.Exercicios[2]
	perto(t, "supino 1RM", supino.MelhorUmRMKg, 87.0, 0.001)
	perto(t, "supino progresso", supino.ProgressoPct, 14.5, 0.001)
	perto(t, "supino volume", supino.VolumeKg, 8097.5, 0.001)
	if a.Zonas.Ate60 != 0 || a.Zonas.De60a75 != 33 || a.Zonas.De75a85 != 33 || a.Zonas.Acima85 != 6 {
		t.Errorf("zonas: %+v", a.Zonas)
	}
}

func TestDemoDeterministica(t *testing.T) {
	a1, _ := Analisar(DemoEntrada())
	a2, _ := Analisar(DemoEntrada())
	j1, _ := json.Marshal(a1)
	j2, _ := json.Marshal(a2)
	if string(j1) != string(j2) {
		t.Error("demo não é determinística")
	}
}

func TestProgressaoEPlato(t *testing.T) {
	// mesmo 1RM três sessões seguidas -> platô
	e := Entrada{Registros: []Registro{
		{Data: "2026-01-05", Exercicio: "Supino reto", Series: []Serie{{Reps: 5, Kg: 80}}},
		{Data: "2026-01-12", Exercicio: "Supino reto", Series: []Serie{{Reps: 5, Kg: 80}}},
		{Data: "2026-01-19", Exercicio: "Supino reto", Series: []Serie{{Reps: 5, Kg: 80}}},
	}}
	a, err := Analisar(e)
	if err != nil {
		t.Fatal(err)
	}
	if !a.Exercicios[0].Plato {
		t.Error("esperava platô")
	}
	perto(t, "progresso zero", a.Exercicios[0].ProgressoPct, 0, 0.001)
	perto(t, "inclinação zero", a.Exercicios[0].InclinacaoKgSemana, 0, 0.001)
}

func TestInclinacaoConhecida(t *testing.T) {
	// y = 2x + 1 -> inclinação 2
	perto(t, "regressão", inclinacao([]float64{0, 1, 2, 3}, []float64{1, 3, 5, 7}), 2, 1e-9)
	perto(t, "um ponto", inclinacao([]float64{0}, []float64{5}), 0, 1e-9)
}

func TestSugestaoProgressaoDupla(t *testing.T) {
	kg, _ := sugestaoProxima(Registro{Series: []Serie{{Reps: 12, Kg: 60}, {Reps: 13, Kg: 60}}})
	perto(t, "sobe 2.5", kg, 62.5, 0.001)
	kg, _ = sugestaoProxima(Registro{Series: []Serie{{Reps: 12, Kg: 120}, {Reps: 12, Kg: 120}}})
	perto(t, "sobe 5 acima de 100", kg, 125, 0.001)
	kg, txt := sugestaoProxima(Registro{Series: []Serie{{Reps: 9, Kg: 60}, {Reps: 8, Kg: 60}}})
	perto(t, "mantém", kg, 60, 0.001)
	if !strings.Contains(txt, "12 reps") {
		t.Errorf("texto: %s", txt)
	}
	kg, _ = sugestaoProxima(Registro{Series: []Serie{{Reps: 15, Kg: 0}}})
	perto(t, "peso corporal", kg, 0, 0.001)
}

func TestSemanaISOEAgrupamento(t *testing.T) {
	// domingo 2026-11-08 pertence à semana que começou segunda 2026-11-02
	e := Entrada{Registros: []Registro{
		{Data: "2026-11-02", Exercicio: "Agachamento", Series: []Serie{{Reps: 5, Kg: 100}}},
		{Data: "2026-11-08", Exercicio: "Agachamento", Series: []Serie{{Reps: 5, Kg: 100}}},
		{Data: "2026-11-09", Exercicio: "Agachamento", Series: []Serie{{Reps: 5, Kg: 100}}},
	}}
	a, err := Analisar(e)
	if err != nil {
		t.Fatal(err)
	}
	if len(a.Semanas) != 2 || a.Semanas[0].Inicio != "2026-11-02" || a.Semanas[0].Sessoes != 2 {
		t.Errorf("semanas: %+v", a.Semanas)
	}
	perto(t, "volume semana 1", a.Semanas[0].VolumeKg, 1000, 0.001)
}

func TestValidacao(t *testing.T) {
	casos := []Entrada{
		{},
		{Registros: []Registro{{Data: "02/11/2026", Exercicio: "Supino reto", Series: []Serie{{Reps: 8, Kg: 60}}}}},
		{Registros: []Registro{{Data: "2026-11-02", Exercicio: " ", Series: []Serie{{Reps: 8, Kg: 60}}}}},
		{Registros: []Registro{{Data: "2026-11-02", Exercicio: "Supino reto"}}},
		{Registros: []Registro{{Data: "2026-11-02", Exercicio: "Supino reto", Series: []Serie{{Reps: 0, Kg: 60}}}}},
		{Registros: []Registro{{Data: "2026-11-02", Exercicio: "Supino reto", Series: []Serie{{Reps: 8, Kg: -1}}}}},
		{Registros: []Registro{{Data: "2026-11-02", Exercicio: "Supino reto", Series: []Serie{{Reps: 8, Kg: 1001}}}}},
	}
	for i, c := range casos {
		if _, err := Analisar(c); err == nil {
			t.Errorf("caso %d deveria falhar", i)
		}
	}
}

func TestPesoCorporal(t *testing.T) {
	e := Entrada{Registros: []Registro{
		{Data: "2026-11-02", Exercicio: "Barra fixa", Series: []Serie{{Reps: 10, Kg: 0}, {Reps: 8, Kg: 0}}},
	}}
	a, err := Analisar(e)
	if err != nil {
		t.Fatal(err)
	}
	perto(t, "volume zero", a.Totais.VolumeKg, 0, 0.001)
	if a.Exercicios[0].Grupo != "costas" || a.Exercicios[0].MelhorUmRMKg != 0 {
		t.Errorf("barra fixa: %+v", a.Exercicios[0])
	}
}

func TestGraficoDeterministicoEConferido(t *testing.T) {
	svg1 := GerarGraficoSVG()
	svg2 := GerarGraficoSVG()
	if svg1 != svg2 {
		t.Error("gráfico não determinístico")
	}
	for _, trecho := range []string{"492 Treino", "2026-W45", "2026-W50", "5980", "34700"} {
		if !strings.Contains(svg1, trecho) {
			t.Errorf("gráfico sem %q", trecho)
		}
	}
	// byte a byte contra o arquivo versionado, quando presente
	if dados, err := os.ReadFile("assets/grafico.svg"); err == nil {
		if string(dados) != svg1 {
			t.Error("assets/grafico.svg difere do gerado; rode: go run . grafico")
		}
	}
}

func TestUIQuadroNegroSemCDN(t *testing.T) {
	for _, trecho := range []string{"492", "Treino", "anilha", "riscar", "127.0.0.1:4920"} {
		if !strings.Contains(paginaQuadro, trecho) {
			t.Errorf("UI sem %q", trecho)
		}
	}
	for _, proibido := range []string{"http://", "https://", "@import", "cdn"} {
		if strings.Contains(paginaQuadro, proibido) {
			t.Errorf("UI contém referência externa %q", proibido)
		}
	}
}

func requisicao(metodo, caminho, corpo string) *httptest.ResponseRecorder {
	var leitor *strings.Reader
	if corpo != "" {
		leitor = strings.NewReader(corpo)
	} else {
		leitor = strings.NewReader("")
	}
	req := httptest.NewRequest(metodo, caminho, leitor)
	rec := httptest.NewRecorder()
	novoMux().ServeHTTP(rec, req)
	return rec
}

func TestAPI(t *testing.T) {
	if rec := requisicao("GET", "/api/saude", ""); rec.Code != http.StatusOK {
		t.Errorf("saude: %d", rec.Code)
	}
	rec := requisicao("GET", "/api/demo", "")
	if rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "34700") {
		t.Errorf("demo: %d %s", rec.Code, rec.Body.String()[:80])
	}
	if rec := requisicao("GET", "/", ""); rec.Code != http.StatusOK || !strings.Contains(rec.Body.String(), "quadro") {
		t.Errorf("raiz: %d", rec.Code)
	}
	valido := `{"registros":[{"data":"2026-11-02","exercicio":"Supino reto","series":[{"reps":8,"kg":60}]}]}`
	if rec := requisicao("POST", "/api/analise", valido); rec.Code != http.StatusOK {
		t.Errorf("analise válida: %d %s", rec.Code, rec.Body.String())
	}
	lista := `[{"data":"2026-11-02","exercicio":"Supino reto","series":[{"reps":8,"kg":60}]}]`
	if rec := requisicao("POST", "/api/analise", lista); rec.Code != http.StatusOK {
		t.Errorf("analise lista solta: %d", rec.Code)
	}
	if rec := requisicao("POST", "/api/analise", "{quebrado"); rec.Code != http.StatusBadRequest {
		t.Errorf("JSON quebrado deveria ser 400: %d", rec.Code)
	}
	if rec := requisicao("POST", "/api/analise", `{"registros":[]}`); rec.Code != http.StatusBadRequest {
		t.Errorf("vazio deveria ser 400: %d", rec.Code)
	}
	if rec := requisicao("GET", "/api/inexistente", ""); rec.Code != http.StatusNotFound {
		t.Errorf("rota inexistente deveria ser 404: %d", rec.Code)
	}
	if rec := requisicao("DELETE", "/api/demo", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("DELETE demo deveria ser 405: %d", rec.Code)
	}
	if rec := requisicao("GET", "/api/analise", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("GET analise deveria ser 405: %d", rec.Code)
	}
	if rec := requisicao("POST", "/", ""); rec.Code != http.StatusMethodNotAllowed {
		t.Errorf("POST raiz deveria ser 405: %d", rec.Code)
	}
}
