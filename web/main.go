//go:build js

// O mesmo currículo, compilado para WebAssembly. A página chama curriculo.*.
package main

import (
	"syscall/js"

	"github.com/AdamGabriel1/curriculo-terminal/tela"
)

func main() {
	t := tela.Nova()
	f := func(fn func([]js.Value)) js.Func {
		return js.FuncOf(func(_ js.Value, a []js.Value) any { fn(a); return t.HTML() })
	}
	js.Global().Set("curriculo", map[string]any{
		"tamanho": f(func(a []js.Value) { t.Tamanho(a[0].Int(), a[1].Int()) }),
		"tecla":   f(func(a []js.Value) { t.Tecla(a[0].String()) }),
		"clique":  f(func(a []js.Value) { t.Clique(a[0].Int(), a[1].Int()) }),
	})
	select {}
}
