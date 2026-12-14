package main

import (
	"encoding/json"
	"fmt"
	"os"
	"strings"
)

const versao = "1.0.0"

func uso() {
	fmt.Print(`492 Treino — o quadro-negro da sua academia, no seu computador.

Uso:
  ara492 demo              diário determinístico de 6 semanas, analisado
  ara492 analise <arq>     analisa um diário JSON ({"registros":[...]})
  ara492 grafico [arq]     gera assets/grafico.svg (ou o caminho dado)
  ara492 serve             quadro web local em http://127.0.0.1:4920
  ara492 help              esta ajuda

Tudo local e privado: nenhum dado sai da máquina.
`)
}

func imprimirAnalise(a Analise) {
	fmt.Printf("Quadro do treino · %s a %s\n", a.Totais.Primeira, a.Totais.Ultima)
	fmt.Printf("%d sessões · %d registros · %d séries · %d reps · volume total %.1f kg\n",
		a.Totais.Sessoes, a.Totais.Registros, a.Totais.Series, a.Totais.Reps, a.Totais.VolumeKg)
	fmt.Println("\nExercícios (por volume):")
	for _, ex := range a.Exercicios {
		plato := ""
		if ex.Plato {
			plato = " · PLATÔ"
		}
		fmt.Printf("  %-20s %-10s %d sessões · volume %7.1f kg · carga máx %5.1f kg · 1RM %5.1f kg (Brzycki %.1f) · progresso %+.1f%% (%+.2f kg/sem)%s\n",
			ex.Exercicio, ex.Grupo, ex.Sessoes, ex.VolumeKg, ex.CargaMaxKg, ex.MelhorUmRMKg, ex.MelhorUmRMBrzycki, ex.ProgressoPct, ex.InclinacaoKgSemana, plato)
		fmt.Printf("  %-20s próxima: %s\n", "", ex.Sugestao)
	}
	fmt.Println("\nVolume semanal:")
	for _, s := range a.Semanas {
		fmt.Printf("  %s (desde %s) · %d sessões · %d séries · %d reps · %.1f kg\n",
			s.Semana, s.Inicio, s.Sessoes, s.Series, s.Reps, s.VolumeKg)
	}
	fmt.Printf("  média semanal: %.1f kg\n", a.VolumeMedioSemana)
	fmt.Println("\nVolume por grupo:")
	for _, g := range a.Grupos {
		fmt.Printf("  %-12s %d séries · %d reps · %.1f kg\n", g.Grupo, g.Series, g.Reps, g.VolumeKg)
	}
	fmt.Printf("\nRecordes: maior carga %.1f kg (%s, %d reps, %s) · maior 1RM estimado %.1f kg (%s) · maior volume numa sessão %.1f kg (%s)\n",
		a.MaiorCarga.Kg, a.MaiorCarga.Exercicio, a.MaiorCarga.Reps, a.MaiorCarga.Data,
		a.MaiorUmRM.Valor, a.MaiorUmRM.Exercicio, a.MaiorVolume.Valor, a.MaiorVolume.Data)
	fmt.Printf("Zonas de intensidade (séries): até 60%% do 1RM: %d · 60–75%%: %d · 75–85%%: %d · acima de 85%%: %d\n",
		a.Zonas.Ate60, a.Zonas.De60a75, a.Zonas.De75a85, a.Zonas.Acima85)
}

func rodarDemo() {
	a, err := Analisar(DemoEntrada())
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	fmt.Println("492 Treino — demo (diário fixo de 6 semanas, 02/11 a 11/12/2026)")
	imprimirAnalise(a)
}

func rodarAnalise(caminho string) {
	dados, err := os.ReadFile(caminho)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro ao ler:", err)
		os.Exit(1)
	}
	var e Entrada
	if err := json.Unmarshal(dados, &e); err != nil {
		// aceita também uma lista solta de registros
		var lista []Registro
		if err2 := json.Unmarshal(dados, &lista); err2 != nil {
			fmt.Fprintln(os.Stderr, "erro: JSON inválido:", err)
			os.Exit(1)
		}
		e.Registros = lista
	}
	a, err := Analisar(e)
	if err != nil {
		fmt.Fprintln(os.Stderr, "erro:", err)
		os.Exit(1)
	}
	imprimirAnalise(a)
}

func main() {
	args := os.Args[1:]
	cmd := "help"
	if len(args) > 0 {
		cmd = strings.ToLower(args[0])
	}
	switch cmd {
	case "demo":
		rodarDemo()
	case "analise", "análise", "scan":
		if len(args) < 2 {
			fmt.Fprintln(os.Stderr, "uso: ara492 analise <arquivo.json>")
			os.Exit(2)
		}
		rodarAnalise(args[1])
	case "grafico", "gráfico":
		destino := "assets/grafico.svg"
		if len(args) > 1 {
			destino = args[1]
		}
		if err := os.MkdirAll(dirDe(destino), 0o755); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		if err := os.WriteFile(destino, []byte(GerarGraficoSVG()), 0o644); err != nil {
			fmt.Fprintln(os.Stderr, "erro:", err)
			os.Exit(1)
		}
		fmt.Println("gráfico escrito em", destino)
	case "serve", "servir":
		servir()
	case "help", "-h", "--help", "ajuda":
		uso()
	case "versao", "--version", "-v":
		fmt.Println("492 Treino", versao)
	default:
		fmt.Fprintf(os.Stderr, "comando desconhecido: %s\n\n", cmd)
		uso()
		os.Exit(2)
	}
}

func dirDe(caminho string) string {
	if i := strings.LastIndex(caminho, "/"); i > 0 {
		return caminho[:i]
	}
	return "."
}
