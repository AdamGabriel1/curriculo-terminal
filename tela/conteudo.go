package tela

type link struct{ nome, url string }
type projeto struct{ nome, feito, texto, url string }
type marco struct{ quando, texto string }

const (
	gh   = "https://github.com/AdamGabriel1/"
	site = "https://adamgabriel1.github.io/"
)

const (
	nome   = "Adam Gabriel Garcia de Souza"
	resumo = "Desenvolvedor full stack em Maués, no Amazonas. Técnico em Informática pelo IFAM Campus Maués, com foco em Linux, NixOS e infraestrutura como código."
	sobre  = "Escrevo aplicações web, APIs REST e ferramentas de desenvolvimento em Python, TypeScript, Go e Rust. O que é repetitivo, automatizo. Também estudo compiladores, linguagens de programação e segurança."
	estudo = "Pesquisa do curso técnico, feita com João Eduardo dos Santos Monteiro e Samuel Kauã Pinheiro dos Santos, com orientação do Prof. Dr. Yuri Freitas Assayag. Preparamos os computadores do laboratório do campus com NixOS e Nix Flakes: 85,7% menos tempo. Voltar atrás depois de uma falha leva de 5 a 10 minutos."
)

var projetos = []projeto{
	{"projeto-nix", "Nix e Bash", "Os laboratórios do campus descritos em código, da minha pesquisa.", gh + "projeto-nix"},
	{"caixa-de-ferramentas", "React e TypeScript", "Ferramentas de imagem, PDF e texto que rodam no navegador, sem enviar nada.", site + "caixa-de-ferramentas/"},
	{"rv32emu", "Go e WebAssembly", "Um processador RISC-V tocado como caixinha de música.", site + "rv32emu/"},
	{"minidb", "Go", "Banco de dados embarcado, com B+Tree e recuperação de falhas.", gh + "minidb"},
	{"edgegate", "Go", "Proxy reverso com login único, balanceamento e limite de acessos.", gh + "edgegate"},
	{"Lumina", "LLVM", "Linguagem de sistemas com tipos estáticos e código gerado por LLVM.", gh + "Lumina"},
	{"Forge", "Rust", "Linter e formatador para Python.", gh + "Forge"},
	{"maues-em-dados", "React e Python", "As escolas de Maués desde 2007, com dados do Censo Escolar.", site + "maues-em-dados/"},
}

var trilha = []marco{
	{"Dez 2023", "Uma maratona na DIO: 190 certificados com data do mesmo mês."},
	{"Set a dez 2024", "Aluno monitor bolsista no IFAM, com 165 horas."},
	{"Dez 2024", "Imersão de back-end da Alura e bootcamps de GitHub Copilot e Azure."},
	{"Mar 2025", "Decola Tech: APIs com Java e Spring Boot, telas com Angular."},
	{"Abr 2025", "Introdução ao RISC-V, da Linux Foundation."},
	{"2025", "Conclusão do técnico em Informática no IFAM Campus Maués."},
	{"Fev 2026", "APIs com Node.js, segurança e agentes de IA."},
}

var contatos = []link{
	{"LinkedIn", "https://www.linkedin.com/in/adam-gabriel-b9479b2a6/"},
	{"GitHub", "https://github.com/AdamGabriel1"},
	{"Portfólio", site + "portfolio/"},
	{"Blog", site + "blog/"},
}

const pesquisaURL = site + "projeto-nix-showcase/"
