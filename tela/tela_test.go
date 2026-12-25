package tela

import (
	"regexp"
	"strings"
	"testing"
	"unicode/utf8"
)

var ansi = regexp.MustCompile("\x1b\\[[0-9;]*m|\x1b\\]8;;.*?\x1b\\\\")

func TestQuadroSempreDoTamanhoDaTela(t *testing.T) {
	for _, tam := range [][2]int{{40, 16}, {42, 30}, {80, 24}, {200, 60}} {
		te := Nova()
		te.Tamanho(tam[0], tam[1])
		for s := range secoes {
			te.ir(s)
			te.mover(99)
			ls := strings.Split(ansi.ReplaceAllString(te.ANSI(), ""), "\n")
			if len(ls) != tam[1] {
				t.Fatalf("%v seção %d: %d linhas", tam, s, len(ls))
			}
			for _, l := range ls {
				if utf8.RuneCountInString(l) != tam[0] {
					t.Fatalf("%v seção %d: linha com %d colunas", tam, s, utf8.RuneCountInString(l))
				}
			}
		}
	}
}

func TestTeclasEClique(t *testing.T) {
	te := Nova()
	te.Tecla("left")
	if te.secao != secContato {
		t.Fatal("esquerda na primeira seção deveria dar a volta")
	}
	te.Tecla("3")
	te.Tecla("up")
	te.Tecla("j")
	if te.item != 1 {
		t.Fatalf("item %d", te.item)
	}
	te.desenhar()
	te.Clique(6, te.listaY+4)
	if te.item != 4 {
		t.Fatalf("clique na lista deu %d", te.item)
	}
	te.Clique(margem(te.l), te.abasY)
	if te.secao != secSobre || !te.Tecla("q") {
		t.Fatal("clique na aba ou q falhou")
	}
}

// No menor celular previsto, nada pode ser cortado sem aviso.
func TestLinkDoProjetoCabeNaTelaPequena(t *testing.T) {
	te := Nova()
	te.Tamanho(40, 24)
	te.ir(secProjetos)
	for i, p := range projetos {
		te.item = i
		if !strings.Contains(te.HTML(), `href="`+p.url+`"`) {
			t.Fatalf("%s sem link", p.nome)
		}
	}
}

func TestAbasCabemNaTelaPequena(t *testing.T) {
	te := Nova()
	te.Tamanho(40, 24)
	s := ansi.ReplaceAllString(te.ANSI(), "")
	for i, nome := range secoes {
		if !strings.Contains(s, " "+nome+" ") {
			t.Fatalf("aba %s cortada", nome)
		}
		te.Clique(abas(40)[i]+1, te.abasY)
		if te.secao != i {
			t.Fatalf("clique em %s foi para %d", nome, te.secao)
		}
	}
}

func TestTextoTemTudo(t *testing.T) {
	s := Texto()
	for _, p := range projetos {
		if !strings.Contains(s, p.url) {
			t.Fatal(p.nome)
		}
	}
}
