const $ = s => document.querySelector(s), tela = $('#tela'), caixa = $('#terminal');
const TECLAS = { ArrowLeft: 'left', ArrowRight: 'right', ArrowUp: 'up', ArrowDown: 'down', h: 'h', j: 'j', k: 'k', l: 'l', 1: '1', 2: '2', 3: '3', 4: '4', 5: '5' };
let cel = { l: 10, a: 20 };
const pintar = html => { tela.innerHTML = html; };
function ajustar() {
  const L = caixa.clientWidth - 20, A = caixa.clientHeight - 20;
  // Pelo menos 42 colunas no celular; letra maior em telas grandes.
  const letra = Math.min(Math.max(15, Math.min(L / 58, A / 40)), L / 42 / razao);
  tela.style.setProperty('--letra', letra + 'px'); cel = { l: letra * razao, a: letra * 1.4 };
  pintar(curriculo.tamanho(Math.floor(L / cel.l + .001), Math.floor(A / cel.a)));
}
let razao = .6;
function medirLetra() { const s = document.createElement('span'); s.textContent = '0'.repeat(100); s.style.cssText = 'position:absolute;font-size:100px'; tela.replaceChildren(s); razao = s.getBoundingClientRect().width / 10000; }
try {
  const go = new Go(), r = await fetch('curriculo.wasm'); if (!r.ok) throw new Error(r.status);
  const { instance } = await WebAssembly.instantiate(await r.arrayBuffer(), go.importObject); go.run(instance);
  await document.fonts.load('400 17px "JetBrains Mono"'); medirLetra(); ajustar(); new ResizeObserver(ajustar).observe(caixa);
  document.querySelectorAll('[data-tecla]').forEach(b => b.onclick = () => pintar(curriculo.tecla(b.dataset.tecla)));
  addEventListener('keydown', ev => { const t = TECLAS[ev.key]; if (!t || ev.ctrlKey || ev.altKey || ev.metaKey) return; ev.preventDefault(); pintar(curriculo.tecla(t)); });
  caixa.addEventListener('click', ev => { if (ev.target.closest('a') || getSelection().toString()) return; const q = tela.getBoundingClientRect(); pintar(curriculo.clique(Math.floor((ev.clientX - q.left) / cel.l), Math.floor((ev.clientY - q.top) / cel.a))); });
} catch (e) {
  // Sem WebAssembly, o currículo em texto continua legível.
  console.error(e); caixa.style.overflow = 'auto'; caixa.style.placeContent = 'start'; tela.style.whiteSpace = 'pre-wrap';
  tela.textContent = await fetch('cv.txt').then(r => r.ok ? r.text() : Promise.reject()).catch(() => 'Não foi possível abrir o currículo. Recarregue a página.');
}
