package tela

import (
	"fmt"
	"html"
	"strings"
	"unicode/utf8"
)

type estilo struct {
	fg, bg  string // rrggbb
	negrito bool
	link    string
}
type celula struct {
	r rune
	e estilo
}

// quadro é a tela em células. Tudo é desenhado aqui, e só no fim vira ANSI ou HTML.
type quadro struct {
	l, a int
	c    []celula
}

func novoQuadro(l, a int, e estilo) *quadro {
	q := &quadro{l, a, make([]celula, l*a)}
	for i := range q.c {
		q.c[i] = celula{' ', e}
	}
	return q
}

// escrever corta o que passa da borda. Sem bg no estilo, mantém o fundo que já estava lá.
func (q *quadro) escrever(x, y int, s string, e estilo) {
	for _, r := range s {
		if x >= 0 && x < q.l && y >= 0 && y < q.a {
			n := e
			if n.bg == "" {
				n.bg = q.c[y*q.l+x].e.bg
			}
			q.c[y*q.l+x] = celula{r, n}
		}
		x++
	}
}

func (q *quadro) percorrer(trecho func(string, estilo), fimLinha func(ultima bool)) {
	for y := 0; y < q.a; y++ {
		linha := q.c[y*q.l : (y+1)*q.l]
		for i := 0; i < len(linha); {
			j := i
			var b strings.Builder
			for j < len(linha) && linha[j].e == linha[i].e {
				b.WriteRune(linha[j].r)
				j++
			}
			trecho(b.String(), linha[i].e)
			i = j
		}
		fimLinha(y == q.a-1)
	}
}

func rgb(h string) string {
	var r, g, b int
	fmt.Sscanf(h, "%02x%02x%02x", &r, &g, &b)
	return fmt.Sprintf("%d;%d;%d", r, g, b)
}

// ANSI usa cor de 24 bits e links OSC 8.
func (q *quadro) ANSI() string {
	var b strings.Builder
	q.percorrer(func(s string, e estilo) {
		peso := "22"
		if e.negrito {
			peso = "1"
		}
		fmt.Fprintf(&b, "\x1b[%s;38;2;%s;48;2;%sm", peso, rgb(e.fg), rgb(e.bg))
		if e.link != "" {
			fmt.Fprintf(&b, "\x1b]8;;%s\x1b\\%s\x1b]8;;\x1b\\", e.link, s)
		} else {
			b.WriteString(s)
		}
	}, func(ultima bool) {
		b.WriteString("\x1b[0m")
		if !ultima {
			b.WriteByte('\n')
		}
	})
	return b.String()
}

func (q *quadro) HTML() string {
	var b strings.Builder
	q.percorrer(func(s string, e estilo) {
		peso := ""
		if e.negrito {
			peso = ";font-weight:700"
		}
		tag, attr := "span", ""
		if e.link != "" {
			tag, attr = "a", fmt.Sprintf(` href="%s"`, html.EscapeString(e.link))
		}
		fmt.Fprintf(&b, `<%s%s style="color:var(--t-%s,#%s);background:var(--t-%s,#%s)%s">%s</%s>`, tag, attr, e.fg, e.fg, e.bg, e.bg, peso, html.EscapeString(s), tag)
	}, func(bool) { b.WriteByte('\n') })
	return b.String()
}

// quebrar parte o texto em linhas de até l colunas.
func quebrar(s string, l int) []string {
	var linhas []string
	atual := ""
	for _, p := range strings.Fields(s) {
		if atual != "" && utf8.RuneCountInString(atual)+1+utf8.RuneCountInString(p) > l {
			linhas = append(linhas, atual)
			atual = ""
		}
		if atual != "" {
			atual += " "
		}
		atual += p
	}
	if atual != "" {
		linhas = append(linhas, atual)
	}
	return linhas
}
