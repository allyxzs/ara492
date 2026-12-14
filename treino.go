package main

import (
	"fmt"
	"math"
	"sort"
	"strings"
	"time"
)

// Serie é uma série executada: repetições com uma carga (kg).
// Kg pode ser 0 para exercícios só com peso corporal.
type Serie struct {
	Reps int     `json:"reps"`
	Kg   float64 `json:"kg"`
}

// Registro é um exercício feito numa data, com suas séries.
type Registro struct {
	Data      string  `json:"data"`
	Exercicio string  `json:"exercicio"`
	Grupo     string  `json:"grupo,omitempty"`
	Series    []Serie `json:"series"`
}

// Entrada é o formato aceito pela CLI e pela API.
type Entrada struct {
	Registros []Registro `json:"registros"`
}

// UmRMEstima o 1RM (uma repetição máxima) pela fórmula de Epley.
// Para 1 repetição devolve a própria carga.
func UmRMEpley(kg float64, reps int) float64 {
	if kg <= 0 || reps <= 0 {
		return 0
	}
	if reps == 1 {
		return kg
	}
	return kg * (1 + float64(reps)/30)
}

// UmRMBrzycki estima o 1RM pela fórmula de Brzycki.
// Não é definida para 37 ou mais repetições (devolve 0).
func UmRMBrzycki(kg float64, reps int) float64 {
	if kg <= 0 || reps <= 0 || reps >= 37 {
		return 0
	}
	if reps == 1 {
		return kg
	}
	return kg * 36 / float64(37-reps)
}

// VolumeSerie é a tonelagem de uma série: reps × kg.
func VolumeSerie(s Serie) float64 {
	return float64(s.Reps) * s.Kg
}

var gruposConhecidos = map[string]string{
	"supino reto":        "peito",
	"supino inclinado":   "peito",
	"crossover":          "peito",
	"agachamento":        "pernas",
	"leg press":          "pernas",
	"cadeira extensora":  "pernas",
	"mesa flexora":       "pernas",
	"levantamento terra": "posterior",
	"stiff":              "posterior",
	"barra fixa":         "costas",
	"remada curvada":     "costas",
	"puxada alta":        "costas",
	"desenvolvimento":    "ombros",
	"elevação lateral":   "ombros",
	"rosca direta":       "braços",
	"tríceps pulley":     "braços",
	"triceps pulley":     "braços",
	"panturrilha em pé":  "panturrilha",
	"abdominal":          "abdômen",
}

// GrupoDe devolve o grupo muscular: o informado, o do catálogo ou "outro".
func GrupoDe(r Registro) string {
	if g := strings.TrimSpace(strings.ToLower(r.Grupo)); g != "" {
		return g
	}
	if g, ok := gruposConhecidos[strings.TrimSpace(strings.ToLower(r.Exercicio))]; ok {
		return g
	}
	return "outro"
}

func validar(e Entrada) error {
	if len(e.Registros) == 0 {
		return fmt.Errorf("nenhum registro informado")
	}
	if len(e.Registros) > 10000 {
		return fmt.Errorf("registros demais: %d (máximo 10000)", len(e.Registros))
	}
	for i, r := range e.Registros {
		if _, err := time.Parse("2006-01-02", r.Data); err != nil {
			return fmt.Errorf("registro %d: data inválida %q (use AAAA-MM-DD)", i+1, r.Data)
		}
		if strings.TrimSpace(r.Exercicio) == "" {
			return fmt.Errorf("registro %d: exercício vazio", i+1)
		}
		if len(r.Series) == 0 {
			return fmt.Errorf("registro %d (%s): nenhuma série", i+1, r.Exercicio)
		}
		for j, s := range r.Series {
			if s.Reps < 1 || s.Reps > 100 {
				return fmt.Errorf("registro %d série %d: reps fora de 1..100 (%d)", i+1, j+1, s.Reps)
			}
			if s.Kg < 0 || s.Kg > 1000 || math.IsNaN(s.Kg) || math.IsInf(s.Kg, 0) {
				return fmt.Errorf("registro %d série %d: carga fora de 0..1000 kg (%v)", i+1, j+1, s.Kg)
			}
		}
	}
	return nil
}

type Totais struct {
	Sessoes   int     `json:"sessoes"`
	Registros int     `json:"registros"`
	Series    int     `json:"series"`
	Reps      int     `json:"reps"`
	VolumeKg  float64 `json:"volume_kg"`
	Primeira  string  `json:"primeira_data"`
	Ultima    string  `json:"ultima_data"`
}

type ExercicioResumo struct {
	Exercicio          string  `json:"exercicio"`
	Grupo              string  `json:"grupo"`
	Sessoes            int     `json:"sessoes"`
	Series             int     `json:"series"`
	Reps               int     `json:"reps"`
	VolumeKg           float64 `json:"volume_kg"`
	CargaMaxKg         float64 `json:"carga_max_kg"`
	MelhorUmRMKg       float64 `json:"melhor_1rm_kg"`
	MelhorUmRMBrzycki  float64 `json:"melhor_1rm_brzycki_kg"`
	PrimeiroUmRMKg     float64 `json:"primeiro_1rm_kg"`
	UltimoUmRMKg       float64 `json:"ultimo_1rm_kg"`
	ProgressoPct       float64 `json:"progresso_pct"`
	InclinacaoKgSemana float64 `json:"inclinacao_kg_semana"`
	Plato              bool    `json:"plato"`
	SugestaoKg         float64 `json:"sugestao_kg"`
	Sugestao           string  `json:"sugestao"`
}

type SemanaResumo struct {
	Semana   string  `json:"semana"` // ex.: 2026-W45
	Inicio   string  `json:"inicio"` // segunda-feira, AAAA-MM-DD
	Sessoes  int     `json:"sessoes"`
	Series   int     `json:"series"`
	Reps     int     `json:"reps"`
	VolumeKg float64 `json:"volume_kg"`
}

type GrupoResumo struct {
	Grupo    string  `json:"grupo"`
	Series   int     `json:"series"`
	Reps     int     `json:"reps"`
	VolumeKg float64 `json:"volume_kg"`
}

type Recorde struct {
	Exercicio string  `json:"exercicio"`
	Data      string  `json:"data"`
	Kg        float64 `json:"kg"`
	Reps      int     `json:"reps"`
	Valor     float64 `json:"valor"`
}

type Zonas struct {
	Ate60   int `json:"ate_60_pct"`
	De60a75 int `json:"de_60_a_75_pct"`
	De75a85 int `json:"de_75_a_85_pct"`
	Acima85 int `json:"acima_85_pct"`
}

type Analise struct {
	Totais            Totais            `json:"totais"`
	Exercicios        []ExercicioResumo `json:"exercicios"`
	Semanas           []SemanaResumo    `json:"semanas"`
	Grupos            []GrupoResumo     `json:"grupos"`
	MaiorCarga        Recorde           `json:"maior_carga"`
	MaiorUmRM         Recorde           `json:"maior_1rm"`
	MaiorVolume       Recorde           `json:"maior_volume_sessao"`
	Zonas             Zonas             `json:"zonas_intensidade"`
	VolumeMedioSemana float64           `json:"volume_medio_semana_kg"`
}

func arredonda(v float64, casas int) float64 {
	p := math.Pow(10, float64(casas))
	return math.Round(v*p) / p
}

// segundaDe devolve a segunda-feira da semana ISO da data.
func segundaDe(t time.Time) time.Time {
	// Weekday: domingo=0 ... sábado=6. Distância até segunda:
	d := (int(t.Weekday()) + 6) % 7
	return time.Date(t.Year(), t.Month(), t.Day()-d, 0, 0, 0, 0, time.UTC)
}

// inclinacao faz regressão linear simples y ~ x e devolve a inclinação.
func inclinacao(xs, ys []float64) float64 {
	n := float64(len(xs))
	if len(xs) < 2 {
		return 0
	}
	var sx, sy, sxx, sxy float64
	for i := range xs {
		sx += xs[i]
		sy += ys[i]
		sxx += xs[i] * xs[i]
		sxy += xs[i] * ys[i]
	}
	den := n*sxx - sx*sx
	if den == 0 {
		return 0
	}
	return (n*sxy - sx*sy) / den
}

// sugestaoProxima aplica progressão dupla simples sobre a última sessão:
// todas as séries com 12+ reps -> sobe a carga; senão mantém e busca reps.
func sugestaoProxima(ultimo Registro) (float64, string) {
	maxKg := 0.0
	minReps := 1 << 30
	for _, s := range ultimo.Series {
		if s.Kg > maxKg {
			maxKg = s.Kg
		}
		if s.Reps < minReps {
			minReps = s.Reps
		}
	}
	if maxKg == 0 {
		return 0, "peso corporal: busque mais repetições ou adicione carga"
	}
	if minReps >= 12 {
		passo := 2.5
		if maxKg >= 100 {
			passo = 5
		}
		return maxKg + passo, fmt.Sprintf("todas as séries com 12+ reps: suba para %.1f kg", maxKg+passo)
	}
	if minReps >= 8 {
		return maxKg, fmt.Sprintf("mantenha %.1f kg e busque 12 reps em todas as séries", maxKg)
	}
	return maxKg, fmt.Sprintf("mantenha %.1f kg e consolide 8+ reps em todas as séries", maxKg)
}

// Analisar calcula volume, 1RM estimado, progressão e volume semanal.
func Analisar(e Entrada) (Analise, error) {
	if err := validar(e); err != nil {
		return Analise{}, err
	}
	regs := make([]Registro, len(e.Registros))
	copy(regs, e.Registros)
	sort.SliceStable(regs, func(i, j int) bool {
		if regs[i].Data != regs[j].Data {
			return regs[i].Data < regs[j].Data
		}
		return regs[i].Exercicio < regs[j].Exercicio
	})

	var a Analise
	a.Totais.Registros = len(regs)
	a.Totais.Primeira = regs[0].Data
	a.Totais.Ultima = regs[len(regs)-1].Data

	datas := map[string]bool{}
	volumePorData := map[string]float64{}
	type acum struct {
		resumo       ExercicioResumo
		datas        map[string]bool
		pontosX      []float64 // semanas desde a primeira sessão do exercício
		pontosY      []float64 // melhor 1RM da sessão
		primeiraData time.Time
		ultimo       Registro
		ultimosUmRM  []float64
	}
	porEx := map[string]*acum{}
	semanas := map[string]*SemanaResumo{}
	semanaDatas := map[string]map[string]bool{}
	grupos := map[string]*GrupoResumo{}

	for _, r := range regs {
		t, _ := time.Parse("2006-01-02", r.Data)
		datas[r.Data] = true
		ac, ok := porEx[r.Exercicio]
		if !ok {
			ac = &acum{datas: map[string]bool{}, primeiraData: t}
			ac.resumo.Exercicio = r.Exercicio
			ac.resumo.Grupo = GrupoDe(r)
			porEx[r.Exercicio] = ac
		}
		ac.datas[r.Data] = true
		ac.ultimo = r

		ano, sem := t.ISOWeek()
		chaveSem := fmt.Sprintf("%04d-W%02d", ano, sem)
		sr, ok := semanas[chaveSem]
		if !ok {
			sr = &SemanaResumo{Semana: chaveSem, Inicio: segundaDe(t).Format("2006-01-02")}
			semanas[chaveSem] = sr
			semanaDatas[chaveSem] = map[string]bool{}
		}
		semanaDatas[chaveSem][r.Data] = true

		gr, ok := grupos[GrupoDe(r)]
		if !ok {
			gr = &GrupoResumo{Grupo: GrupoDe(r)}
			grupos[GrupoDe(r)] = gr
		}

		melhorSessao := 0.0
		for _, s := range r.Series {
			vol := VolumeSerie(s)
			a.Totais.Series++
			a.Totais.Reps += s.Reps
			a.Totais.VolumeKg += vol
			volumePorData[r.Data] += vol
			ac.resumo.Series++
			ac.resumo.Reps += s.Reps
			ac.resumo.VolumeKg += vol
			sr.Series++
			sr.Reps += s.Reps
			sr.VolumeKg += vol
			gr.Series++
			gr.Reps += s.Reps
			gr.VolumeKg += vol
			if s.Kg > ac.resumo.CargaMaxKg {
				ac.resumo.CargaMaxKg = s.Kg
			}
			um := UmRMEpley(s.Kg, s.Reps)
			if um > melhorSessao {
				melhorSessao = um
			}
			if um > ac.resumo.MelhorUmRMKg {
				ac.resumo.MelhorUmRMKg = um
				ac.resumo.MelhorUmRMBrzycki = UmRMBrzycki(s.Kg, s.Reps)
			}
			if s.Kg > a.MaiorCarga.Kg || (s.Kg == a.MaiorCarga.Kg && s.Reps > a.MaiorCarga.Reps) {
				a.MaiorCarga = Recorde{Exercicio: r.Exercicio, Data: r.Data, Kg: s.Kg, Reps: s.Reps, Valor: s.Kg}
			}
			if um > a.MaiorUmRM.Valor {
				a.MaiorUmRM = Recorde{Exercicio: r.Exercicio, Data: r.Data, Kg: s.Kg, Reps: s.Reps, Valor: arredonda(um, 1)}
			}
		}
		ac.pontosX = append(ac.pontosX, t.Sub(ac.primeiraData).Hours()/(24*7))
		ac.pontosY = append(ac.pontosY, melhorSessao)
		ac.ultimosUmRM = append(ac.ultimosUmRM, melhorSessao)
	}
	a.Totais.Sessoes = len(datas)
	a.Totais.VolumeKg = arredonda(a.Totais.VolumeKg, 1)

	for data, vol := range volumePorData {
		if vol > a.MaiorVolume.Valor || (vol == a.MaiorVolume.Valor && data < a.MaiorVolume.Data) {
			a.MaiorVolume = Recorde{Data: data, Valor: arredonda(vol, 1)}
		}
	}

	// Zonas de intensidade: carga da série vs. melhor 1RM do exercício.
	for _, r := range regs {
		melhor := porEx[r.Exercicio].resumo.MelhorUmRMKg
		if melhor <= 0 {
			continue
		}
		for _, s := range r.Series {
			pct := s.Kg / melhor * 100
			switch {
			case pct < 60:
				a.Zonas.Ate60++
			case pct < 75:
				a.Zonas.De60a75++
			case pct < 85:
				a.Zonas.De75a85++
			default:
				a.Zonas.Acima85++
			}
		}
	}

	for _, ac := range porEx {
		r := ac.resumo
		r.Sessoes = len(ac.datas)
		r.VolumeKg = arredonda(r.VolumeKg, 1)
		r.MelhorUmRMKg = arredonda(r.MelhorUmRMKg, 1)
		r.MelhorUmRMBrzycki = arredonda(r.MelhorUmRMBrzycki, 1)
		if len(ac.pontosY) > 0 {
			r.PrimeiroUmRMKg = arredonda(ac.pontosY[0], 1)
			r.UltimoUmRMKg = arredonda(ac.pontosY[len(ac.pontosY)-1], 1)
			if ac.pontosY[0] > 0 {
				r.ProgressoPct = arredonda((ac.pontosY[len(ac.pontosY)-1]-ac.pontosY[0])/ac.pontosY[0]*100, 1)
			}
		}
		r.InclinacaoKgSemana = arredonda(inclinacao(ac.pontosX, ac.pontosY), 2)
		// Platô: últimas 3 sessões com variação de 1RM abaixo de 1%.
		if n := len(ac.ultimosUmRM); n >= 3 {
			ult := ac.ultimosUmRM[n-3:]
			mn, mx := ult[0], ult[0]
			for _, v := range ult {
				mn = math.Min(mn, v)
				mx = math.Max(mx, v)
			}
			if mx > 0 && (mx-mn)/mx < 0.01 {
				r.Plato = true
			}
		}
		r.SugestaoKg, r.Sugestao = sugestaoProxima(ac.ultimo)
		a.Exercicios = append(a.Exercicios, r)
	}
	sort.Slice(a.Exercicios, func(i, j int) bool {
		if a.Exercicios[i].VolumeKg != a.Exercicios[j].VolumeKg {
			return a.Exercicios[i].VolumeKg > a.Exercicios[j].VolumeKg
		}
		return a.Exercicios[i].Exercicio < a.Exercicios[j].Exercicio
	})

	for chave, sr := range semanas {
		sr.Sessoes = len(semanaDatas[chave])
		sr.VolumeKg = arredonda(sr.VolumeKg, 1)
		a.Semanas = append(a.Semanas, *sr)
	}
	sort.Slice(a.Semanas, func(i, j int) bool { return a.Semanas[i].Semana < a.Semanas[j].Semana })
	if len(a.Semanas) > 0 {
		a.VolumeMedioSemana = arredonda(a.Totais.VolumeKg/float64(len(a.Semanas)), 1)
	}
	for _, gr := range grupos {
		gr.VolumeKg = arredonda(gr.VolumeKg, 1)
		a.Grupos = append(a.Grupos, *gr)
	}
	sort.Slice(a.Grupos, func(i, j int) bool {
		if a.Grupos[i].VolumeKg != a.Grupos[j].VolumeKg {
			return a.Grupos[i].VolumeKg > a.Grupos[j].VolumeKg
		}
		return a.Grupos[i].Grupo < a.Grupos[j].Grupo
	})
	return a, nil
}

// DemoEntrada é o diário determinístico de 6 semanas da demonstração.
// Datas fixas: não depende de relógio, git ou mtime do checkout.
func DemoEntrada() Entrada {
	segundas := []string{"2026-11-02", "2026-11-09", "2026-11-16", "2026-11-23", "2026-11-30", "2026-12-07"}
	// cargas por semana (kg) e reps das 3 séries
	supinoKg := []float64{60, 62.5, 65, 67.5, 70, 72.5}
	supinoReps := [][3]int{{8, 8, 7}, {8, 7, 7}, {8, 8, 6}, {7, 7, 6}, {7, 6, 6}, {6, 6, 5}}
	desenvKg := []float64{30, 30, 32.5, 32.5, 35, 37.5}
	desenvReps := [][3]int{{10, 9, 8}, {11, 10, 9}, {10, 9, 8}, {11, 10, 10}, {10, 9, 8}, {8, 8, 7}}
	agachKg := []float64{80, 85, 90, 92.5, 95, 100}
	agachReps := [][3]int{{8, 8, 8}, {8, 7, 7}, {7, 7, 6}, {7, 6, 6}, {6, 6, 5}, {5, 5, 5}}
	terraKg := []float64{110, 115, 120, 125, 127.5, 130}
	terraReps := [][3]int{{6, 6, 5}, {6, 5, 5}, {5, 5, 5}, {5, 5, 4}, {5, 4, 4}, {5, 5, 4}}

	series := func(kg float64, reps [3]int) []Serie {
		return []Serie{{Reps: reps[0], Kg: kg}, {Reps: reps[1], Kg: kg}, {Reps: reps[2], Kg: kg}}
	}
	maisDias := func(data string, dias int) string {
		t, _ := time.Parse("2006-01-02", data)
		return t.AddDate(0, 0, dias).Format("2006-01-02")
	}
	var regs []Registro
	for i, seg := range segundas {
		regs = append(regs,
			Registro{Data: seg, Exercicio: "Supino reto", Series: series(supinoKg[i], supinoReps[i])},
			Registro{Data: seg, Exercicio: "Desenvolvimento", Series: series(desenvKg[i], desenvReps[i])},
			Registro{Data: maisDias(seg, 2), Exercicio: "Agachamento", Series: series(agachKg[i], agachReps[i])},
			Registro{Data: maisDias(seg, 4), Exercicio: "Levantamento terra", Series: series(terraKg[i], terraReps[i])},
		)
	}
	return Entrada{Registros: regs}
}
