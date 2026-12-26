# Currículo no terminal

O meu currículo como um programa de terminal, em Go com [Bubble Tea](https://github.com/charmbracelet/bubbletea). O mesmo código, compilado para WebAssembly, roda na página do projeto.

    go install github.com/AdamGabriel1/curriculo-terminal@latest
    curriculo-terminal            # setas navegam, q sai
    curriculo-terminal --texto    # só o texto

Sem instalar nada:

    curl https://adamgabriel1.github.io/curriculo-terminal/cv.txt

## Como funciona

`tela/` tem o conteúdo, as teclas e o desenho em células, e não sabe onde está rodando. `main.go` liga a tela ao Bubble Tea e `web/` liga ao navegador. Para mudar um texto, edite `tela/conteudo.go`.

## Rodar o site

    ./montar.sh && python3 -m http.server 8000 -d _site
    go test ./...

## Publicar

Em Settings, Pages, escolha "GitHub Actions" como fonte. Cada push na `main` testa, compila e publica.

Visual: `css/tokens.css`, `components.css` e `tema.css` são cópias do design system do [portfolio](https://github.com/AdamGabriel1/portfolio) usadas no blog. Só `css/styles.css` é deste site.

## Licença

MIT. Veja [LICENSE](LICENSE).
