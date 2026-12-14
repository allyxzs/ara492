package main

import (
	"fmt"
	"strings"
)

// GerarGraficoSVG desenha o gráfico da demo como quadro-negro:
// barras de giz do volume semanal + linha do 1RM do supino.
// Saída determinística, conferida byte a byte no CI.
func GerarGraficoSVG() string {
	a, err := Analisar(DemoEntrada())
	if err != nil {
		panic(err)
	}
	// 1RM do supino por sessão, direto dos registros da demo.
	var supino []float64
	for _, r := range DemoEntrada().Registros {
		if r.Exercicio != "Supino reto" {
			continue
		}
		melhor := 0.0
		for _, s := range r.Series {
			if v := UmRMEpley(s.Kg, s.Reps); v > melhor {
				melhor = v
			}
		}
		supino = append(supino, melhor)
	}

	const W, H = 820, 460
	maxVol := 0.0
	for _, s := range a.Semanas {
		if s.VolumeKg > maxVol {
			maxVol = s.VolumeKg
		}
	}
	var b strings.Builder
	b.WriteString(`<svg xmlns="http://www.w3.org/2000/svg" width="820" height="460" viewBox="0 0 820 460">` + "\n")
	// moldura de madeira + quadro
	b.WriteString(`<rect width="820" height="460" fill="#6b4a2f"/>` + "\n")
	b.WriteString(`<rect x="14" y="14" width="792" height="432" fill="#22302a"/>` + "\n")
	// manchas de giz apagado
	for _, m := range [][4]int{{90, 70, 150, 26}, {560, 110, 180, 20}, {300, 380, 220, 18}, {640, 330, 120, 16}} {
		fmt.Fprintf(&b, `<ellipse cx="%d" cy="%d" rx="%d" ry="%d" fill="#ffffff" opacity="0.045"/>`+"\n", m[0], m[1], m[2], m[3])
	}
	b.WriteString(`<text x="48" y="58" font-family="'Segoe Print','Bradley Hand',cursive" font-size="27" fill="#f4f1e6">492 Treino — 6 semanas no quadro</text>` + "\n")
	fmt.Fprintf(&b, `<text x="48" y="86" font-family="monospace" font-size="14" fill="#cfd8c9">volume semanal (kg) em barras · 1RM estimado do supino em linha amarela</text>`+"\n")

	// área do gráfico: x 70..770, y 120..380
	const x0, x1, yTop, yBase = 70.0, 770.0, 130.0, 380.0
	// linhas de pauta do quadro
	for i := 0; i <= 4; i++ {
		y := yBase - (yBase-yTop)*float64(i)/4
		fmt.Fprintf(&b, `<line x1="%.0f" y1="%.0f" x2="%.0f" y2="%.0f" stroke="#ffffff" stroke-opacity="0.14" stroke-dasharray="5 6"/>`+"\n", x0, y, x1, y)
		fmt.Fprintf(&b, `<text x="%.0f" y="%.0f" text-anchor="end" font-family="monospace" font-size="11" fill="#aebba8">%.0f</text>`+"\n", x0-8, y+4, maxVol*float64(i)/4)
	}
	n := len(a.Semanas)
	passo := (x1 - x0) / float64(n)
	for i, s := range a.Semanas {
		h := (yBase - yTop) * s.VolumeKg / maxVol
		x := x0 + passo*float64(i) + passo*0.22
		w := passo * 0.56
		fmt.Fprintf(&b, `<rect x="%.1f" y="%.1f" width="%.1f" height="%.1f" fill="none" stroke="#f4f1e6" stroke-width="2.4"/>`+"\n", x, yBase-h, w, h)
		// hachura de giz dentro da barra
		for k := 1; k <= 3; k++ {
			yy := yBase - h*float64(k)/4
			fmt.Fprintf(&b, `<line x1="%.1f" y1="%.1f" x2="%.1f" y2="%.1f" stroke="#f4f1e6" stroke-opacity="0.35" stroke-width="1.6"/>`+"\n", x+3, yy, x+w-3, yy-5)
		}
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="12" fill="#f4f1e6">%.0f</text>`+"\n", x+w/2, yBase-h-8, s.VolumeKg)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.0f" text-anchor="middle" font-family="monospace" font-size="11" fill="#cfd8c9">%s</text>`+"\n", x+w/2, yBase+20, s.Semana)
	}
	// linha do 1RM do supino (escala própria 70..95 kg mapeada na área)
	minRM, maxRM := 70.0, 95.0
	var pts []string
	for i, v := range supino {
		x := x0 + passo*float64(i) + passo/2
		y := yBase - (yBase-yTop)*(v-minRM)/(maxRM-minRM)
		pts = append(pts, fmt.Sprintf("%.1f,%.1f", x, y))
	}
	fmt.Fprintf(&b, `<polyline points="%s" fill="none" stroke="#f2d16b" stroke-width="3" stroke-linecap="round"/>`+"\n", strings.Join(pts, " "))
	for i, v := range supino {
		x := x0 + passo*float64(i) + passo/2
		y := yBase - (yBase-yTop)*(v-minRM)/(maxRM-minRM)
		fmt.Fprintf(&b, `<circle cx="%.1f" cy="%.1f" r="4.5" fill="#22302a" stroke="#f2d16b" stroke-width="2.6"/>`+"\n", x, y)
		fmt.Fprintf(&b, `<text x="%.1f" y="%.1f" text-anchor="middle" font-family="monospace" font-size="11.5" fill="#f2d16b">%.1f</text>`+"\n", x, y-11, v)
	}
	// halter desenhado a giz no canto
	b.WriteString(`<g stroke="#f4f1e6" stroke-width="3" fill="none" stroke-linecap="round">` +
		`<line x1="668" y1="66" x2="756" y2="66"/>` +
		`<rect x="676" y="44" width="10" height="44" rx="3"/><rect x="690" y="50" width="8" height="32" rx="3"/>` +
		`<rect x="738" y="44" width="10" height="44" rx="3"/><rect x="726" y="50" width="8" height="32" rx="3"/></g>` + "\n")
	fmt.Fprintf(&b, `<text x="48" y="432" font-family="monospace" font-size="12.5" fill="#aebba8">total %.0f kg · %d sessões · maior 1RM %.1f kg (%s)</text>`+"\n",
		a.Totais.VolumeKg, a.Totais.Sessoes, a.MaiorUmRM.Valor, a.MaiorUmRM.Exercicio)
	b.WriteString("</svg>\n")
	return b.String()
}
