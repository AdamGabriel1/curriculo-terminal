// Package tela é o currículo inteiro: estado, teclas e desenho. Não sabe se está num terminal ou no navegador.
package tela

import (
	"fmt"
	"strings"
	"unicode/utf8"
)

const (
	// Paleta do design system do portfólio. No tema claro, o CSS da página troca cada uma.
	fundo, papel, claro          = "141920", "222b37", "eef2f6"
	ardosia, neve, gelo, apoio   = "6c84a3", "f2fbfd", "b5e3ea", "969da8"
	secSobre, secPesquisa        = 0, 1
	secProjetos, secTrilha       = 2, 3
	secContato, minimoL, minimoA = 4, 40, 16
)

var secoes = []string{"Sobre", "Pesquisa", "Projetos", "Trilha", "Contato"}

type Tela struct {
	Sair          string // aviso de como sair, no rodapé; vazio no navegador
	l, a          int
	secao, item   int
	rolagem       int
	abasY, listaY int // onde as abas e a lista ficaram, para o clique
}

// abas diz a coluna onde cada aba começa. Em tela estreita, vizinhas dividem o espaço.
func abas(l int) []int {
	x, folga := margem(l)-1, 2
	if l < 60 {
		folga = 1
	}
	xs := make([]int, len(secoes))
	for i, s := range secoes {
		xs[i] = x
		x += utf8.RuneCountInString(s) + folga
	}
	return xs
}

func Nova() *Tela { return &Tela{l: 80, a: 24} }

func (t *Tela) Tamanho(l, a int) { t.l, t.a = max(l, minimoL), max(a, minimoA); t.rolagem = 0 }

func (t *Tela) ir(secao int) { t.secao, t.rolagem = (secao+len(secoes))%len(secoes), 0 }

// Tecla recebe os nomes de tecla do Bubble Tea. Devolve true para sair.
func (t *Tela) Tecla(k string) bool {
	switch k {
	case "q", "esc", "ctrl+c":
		return true
	case "right", "l", "tab":
		t.ir(t.secao + 1)
	case "left", "h", "shift+tab":
		t.ir(t.secao - 1)
	case "down", "j":
		t.mover(1)
	case "up", "k":
		t.mover(-1)
	case "1", "2", "3", "4", "5":
		t.ir(int(k[0] - '1'))
	}
	return false
}

func (t *Tela) mover(n int) {
	if t.secao == secProjetos {
		t.item = min(max(t.item+n, 0), len(projetos)-1)
	} else {
		t.rolagem = max(t.rolagem+n, 0) // o fim é ajustado ao desenhar
	}
}

// Clique recebe a célula clicada.
func (t *Tela) Clique(x, y int) {
	if y == t.abasY {
		for i, pos := range abas(t.l) {
			if x >= pos && x < pos+utf8.RuneCountInString(secoes[i])+1 {
				t.ir(i)
			}
		}
	} else if i := y - t.listaY; t.secao == secProjetos && i >= 0 && i < len(projetos) {
		t.item = i
	}
}

func margem(l int) int {
	if l < 60 {
		return 1
	}
	return 4
}

// Letras de 5 linhas; cada # vira dois espaços pintados, para não depender da fonte.
var letras = []string{
	" ##  ###   ##  #   #",
	"#  # #  # #  # ## ##",
	"#### #  # #### # # #",
	"#  # #  # #  # #   #",
	"#  # ###  #  # #   #",
}

func (t *Tela) desenhar() *quadro {
	q := novoQuadro(t.l, t.a, estilo{fg: claro, bg: fundo})
	m, y := margem(t.l), 1
	util := min(t.l-2*m, 84)
	if t.a >= 26 && util >= 40 {
		cores := []string{neve, "d4eff4", gelo, "91b4c7", ardosia}
		for i, linha := range letras {
			for j, c := range linha {
				if c == '#' {
					q.escrever(m+j*2, y+i, "  ", estilo{fg: claro, bg: cores[i]})
				}
			}
		}
		if t.l >= 84 {
			q.escrever(m+44, y+3, "Gabriel Garcia", estilo{fg: claro, negrito: true})
			q.escrever(m+44, y+4, "de Souza", estilo{fg: claro, negrito: true})
		}
		y += 6
	} else {
		q.escrever(m, y, nome, estilo{fg: neve, negrito: true})
		y += 2
	}
	t.abasY = y
	xs := abas(t.l)
	for i, s := range secoes {
		q.escrever(xs[i], y, " "+s+" ", estilo{fg: claro, bg: papel})
	}
	q.escrever(xs[t.secao], y, " "+secoes[t.secao]+" ", estilo{fg: fundo, bg: neve, negrito: true})
	y += 2
	altura := t.a - y - 2
	if t.secao == secProjetos {
		t.projetos(q, m, y, util, altura)
	} else {
		ls := t.linhas(util)
		t.rolagem = min(t.rolagem, max(0, len(ls)-altura))
		for i := 0; i < altura && i+t.rolagem < len(ls); i++ {
			x := m
			for _, p := range ls[i+t.rolagem] {
				q.escrever(x, y+i, p.s, p.e)
				x += utf8.RuneCountInString(p.s)
			}
		}
		if len(ls) > altura+t.rolagem {
			q.escrever(m, t.a-2, "Tem mais abaixo", estilo{fg: gelo, negrito: true})
		}
	}
	q.escrever(m, t.a-1, "setas navegam, 1 a 5 vão direto"+t.Sair, estilo{fg: apoio})
	return q
}

func (t *Tela) projetos(q *quadro, m, y, util, altura int) {
	t.listaY = y
	largo := util >= 70
	for i, p := range projetos {
		if i >= altura {
			break
		}
		e := estilo{fg: claro}
		if i == t.item {
			e = estilo{fg: fundo, bg: ardosia, negrito: true}
		}
		q.escrever(m, y+i, fmt.Sprintf(" %-21s", p.nome), e)
	}
	p, dx, dy, l := projetos[t.item], m, y+len(projetos)+1, util
	if largo {
		dx, dy, l = m+26, y, util-26
	}
	q.escrever(dx, dy, p.nome, estilo{fg: neve, negrito: true})
	q.escrever(dx, dy+1, p.feito, estilo{fg: apoio})
	dy += 2
	if largo {
		dy++
	}
	for _, s := range quebrar(p.texto, l) {
		q.escrever(dx, dy, s, estilo{fg: claro})
		dy++
	}
	q.escrever(dx, dy, "Abrir "+p.nome, estilo{fg: gelo, negrito: true, link: p.url})
}

type pedaco struct {
	s string
	e estilo
}

func (t *Tela) linhas(l int) (ls [][]pedaco) {
	por := func(e estilo, ss ...string) {
		for _, s := range ss {
			ls = append(ls, []pedaco{{s, e}})
		}
	}
	texto, forte := estilo{fg: claro}, estilo{fg: neve, negrito: true}
	vazia := func() { por(texto, "") }
	corpo := min(l, 68)
	switch t.secao {
	case secSobre:
		por(forte, quebrar(resumo, corpo)...)
		vazia()
		por(texto, quebrar(sobre, corpo)...)
		vazia()
		por(forte, "Uso todo dia")
		por(texto, quebrar("CachyOS com niri e zsh. Também gosto muito de Arch e NixOS.", corpo)...)
	case secPesquisa:
		por(forte, quebrar("Preparar 10 computadores", corpo)...)
		vazia()
		// Barras na mesma escala: 840 e 120 minutos.
		cheia := min(l, 70)
		barra := func(rotulo string, min int, cor string) {
			por(texto, rotulo)
			larg := (cheia*min + 420) / 840
			n := fmt.Sprintf(" %d min", min)
			if larg > len(n) {
				ls = append(ls, []pedaco{{n + strings.Repeat(" ", larg-len(n)), estilo{fg: fundo, bg: cor, negrito: true}}})
			} else {
				ls = append(ls, []pedaco{{strings.Repeat(" ", larg), estilo{fg: fundo, bg: cor}}, {n, estilo{fg: cor, negrito: true}}})
			}
		}
		barra("À mão", 840, ardosia)
		vazia()
		barra("Com NixOS", 120, gelo)
		vazia()
		por(texto, quebrar(estudo, corpo)...)
		vazia()
		por(estilo{fg: gelo, negrito: true, link: pesquisaURL}, "Ler a pesquisa")
	case secTrilha:
		for _, c := range trilha {
			for i, s := range quebrar(c.texto, corpo-16) {
				quando := ""
				if i == 0 {
					quando = c.quando
				}
				ls = append(ls, []pedaco{{fmt.Sprintf("%-16s", quando), forte}, {s, texto}})
			}
		}
	case secContato:
		por(forte, "Vamos conversar")
		vazia()
		for _, c := range contatos {
			endereco := strings.TrimSuffix(strings.TrimPrefix(strings.TrimPrefix(c.url, "https://"), "www."), "/")
			if len(endereco) > l-11 {
				endereco = "Abrir"
			}
			ls = append(ls, []pedaco{{fmt.Sprintf("%-11s", c.nome), estilo{fg: apoio, negrito: true}}, {endereco, estilo{fg: gelo, link: c.url}}})
		}
	}
	return ls
}

func (t *Tela) ANSI() string { return t.desenhar().ANSI() }
func (t *Tela) HTML() string { return t.desenhar().HTML() }

// Texto é o currículo corrido, sem cor, para curl, impressão e leitor de tela.
func Texto() string {
	var b strings.Builder
	titulo := func(s string) { fmt.Fprintf(&b, "\n%s\n%s\n", s, strings.Repeat("-", utf8.RuneCountInString(s))) }
	corrido := func(s, recuo string) {
		for _, l := range quebrar(s, 76-len(recuo)) {
			b.WriteString(recuo + l + "\n")
		}
	}
	b.WriteString(nome + "\n")
	corrido(resumo, "")
	b.WriteByte('\n')
	corrido(sobre, "")
	titulo("Pesquisa")
	corrido("Preparar 10 computadores: 840 minutos à mão, 120 com NixOS.", "")
	corrido(estudo, "")
	b.WriteString(pesquisaURL + "\n")
	titulo("Projetos")
	for _, p := range projetos {
		fmt.Fprintf(&b, "%s (%s)\n", p.nome, p.feito)
		corrido(p.texto, "  ")
		b.WriteString("  " + p.url + "\n")
	}
	titulo("Trilha")
	for _, c := range trilha {
		fmt.Fprintf(&b, "%-16s%s\n", c.quando, c.texto)
	}
	titulo("Contato")
	for _, c := range contatos {
		fmt.Fprintf(&b, "%-11s%s\n", c.nome, c.url)
	}
	return b.String()
}
