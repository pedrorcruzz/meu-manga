<p align="center">
  <img src="app/frontend/public/favicon.svg" width="120" alt="Meu Mangá" />
</p>

<h1 align="center">Meu Mangá</h1>

<p align="center">
  Baixador local de mangás com interface web. Busque, monte volumes e baixe direto no seu computador.
</p>

<p align="center">
  <img alt="Brasil" src="https://flagcdn.com/br.svg" width="60" />
</p>

<p align="center">
  <img alt="macOS" src="https://img.shields.io/badge/macOS-000000?logo=apple&logoColor=white" />
  <img alt="Linux" src="https://img.shields.io/badge/Linux-1a1a1a?logo=linux&logoColor=white" />
  <img alt="Windows" src="https://img.shields.io/badge/Windows-0078D6?logo=data:image/svg%2Bxml;base64,PHN2ZyB4bWxucz0iaHR0cDovL3d3dy53My5vcmcvMjAwMC9zdmciIHZpZXdCb3g9IjAgMCAyNCAyNCIgZmlsbD0iI2ZmZiI%2BPHBhdGggZD0iTTAgMy40IDkuOCAydjkuNUgwem0xMC45LTEuNUwyNCAwdjExLjRIMTAuOXpNMCAxMi42aDkuOHY5LjVMMCAyMC42em0xMC45IDBIMjRWMjRsLTEzLjEtMS45eiIvPjwvc3ZnPg%3D%3D" />
</p>

|  |  |
|:--:|:--:|
| ![Home](docs/screenshots/home.png) | ![Meus Mangás](docs/screenshots/biblioteca.png) |
| ![Revisar e baixar](docs/screenshots/revisar-baixar.png) | ![Ver & Editar volumes](docs/screenshots/ver-editar.png) |
| ![Editar capa por formato](docs/screenshots/capa-formato.png) | ![Downloads](docs/screenshots/downloads.png) |

<p align="center">
  <img src="docs/screenshots/preview-capitulos.png" alt="Preview das páginas de um capítulo, com as ações de capa e páginas" width="760" />
</p>

<br>

### Sobre

**Meu Mangá** é um app web local (roda na sua máquina) para baixar mangás de forma
organizada. Você busca a obra, vê os capítulos, monta volumes (inclusive com capa) e
baixa tudo em JPGs numerados, prontos pro seu leitor ou pro Kindle.

É um **programa só** para Windows, macOS e Linux: dois cliques, ele abre no navegador
e fica no ícone da bandeja até você sair.

### Recursos

- **Buscar e baixar** por conectores (um site = um conector), em JPGs numerados
  prontos pro leitor.
- **Montar volumes** do jeito que quiser: agrupar capítulos, definir capa e o formato
  do nome dos volumes.
- **Ver & Editar volumes** direto na pasta em disco, sem re-baixar: mover capítulos
  entre volumes, corrigir números, reordenar/apagar páginas e mexer nas capas — as
  páginas se renumeram sozinhas.
- **Capa por formato**: ao adicionar/trocar a capa, dá pra redimensionar para a
  resolução exata do seu **Kindle** (busca por modelo — todos os aparelhos) ou um
  **tamanho personalizado**. O resize é de **alta qualidade** e serve pra qualquer
  aparelho, não só Kindle.
- **Editar capa em massa**: aplica um formato à capa (1ª página do 1º capítulo) de
  **todos os volumes** de uma vez.
- **Histórico do formato + voltar ao original**: o app guarda a capa original e o
  formato aplicado, então você vê que a capa foi alterada, qual formato foi usado, e
  pode **reverter** quando quiser.
- **Biblioteca "Meus Mangás"** e **histórico de downloads** com re-download por
  capítulo.
- **App de verdade**: `.exe` no Windows, `.app` no macOS e AppImage no Linux, com
  ícone na bandeja para abrir e sair.

### 1. Download (recomendado)

Baixe a versão do seu sistema na página de
<a href="https://github.com/pedrorcruzz/meu-manga/releases/latest" target="_blank" rel="noreferrer"><strong>Releases</strong></a>.
Não precisa instalar Go, Node nem nada: é um programa só.

| Sistema | Arquivo | Como abrir |
|---|---|---|
| **Windows** | `MeuManga-…-windows-x64.zip` | Extraia e dê dois cliques no `MeuManga.exe` |
| **macOS** (Apple Silicon e Intel) | `MeuManga-…-macos.dmg` | Abra o `.dmg` e arraste o **Meu Mangá** para **Aplicativos** |
| **Linux** | `MeuManga-…-linux-x86_64.AppImage` | Dê permissão de execução e dois cliques (ou use o `.tar.gz`) |

O app abre sozinho no navegador (`http://localhost:8080`) e fica com o ícone na
**bandeja do sistema** (na barra de menu, no Mac). Clicando no ícone você reabre o
app ou **Sai**. Se abrir o programa de novo com ele já rodando, ele só abre o
navegador.

<details>
<summary><strong>Primeira vez no macOS</strong> ("não pode ser aberto porque o desenvolvedor não pode ser verificado")</summary>

<br>

O app não é assinado com conta da Apple. Na primeira vez, clique com o **botão
direito** no Meu Mangá em Aplicativos → **Abrir** → **Abrir**. Se o macOS não
mostrar a opção, rode no Terminal:

```bash
xattr -dr com.apple.quarantine "/Applications/Meu Mangá.app"
```

</details>

<details>
<summary><strong>Primeira vez no Windows</strong> (tela azul do SmartScreen)</summary>

<br>

Clique em **Mais informações** → **Executar assim mesmo**. Isso aparece porque o
`.exe` não tem certificado pago de assinatura.

</details>

<details>
<summary><strong>Linux</strong>: AppImage e bandeja</summary>

<br>

```bash
chmod +x MeuManga-*-linux-x86_64.AppImage
./MeuManga-*-linux-x86_64.AppImage
```

O ícone na bandeja usa o padrão StatusNotifierItem (KDE, XFCE, Cinnamon e GNOME
com a extensão *AppIndicator*). Sem bandeja o app funciona igual; para sair, use
o botão **Encerrar** dentro do app.

</details>

**Estrutura dos arquivos baixados:**

```
Downloads/
└── Nome do Mangá/
    └── Nome do Mangá V001/
        └── Cap 1/
            ├── 001.jpg
            ├── 002.jpg
            └── ...
```

**Encerrar o programa:** pelo ícone na bandeja (**Sair**) ou pelo botão
**Encerrar** no canto superior direito do app. Os dois desligam tudo e liberam a
porta.

### 2. Conectores

O Meu Mangá busca os mangás através de conectores. Cada site é um conector.

<details open>
<summary>🌸 <strong>Sakura Mangás</strong></summary>

<br>

Mangás em PT-BR. O site é protegido por Cloudflare, então, uma vez, abra
<a href="https://sakuramangas.org/" target="_blank" rel="noreferrer">sakuramangas.org</a>
no seu navegador e passe o desafio "Um momento…". O app acha esse cookie
sozinho (Chrome, Edge, Brave, Opera, Opera GX, Vivaldi, Arc, Dia…) e usa o mesmo
"jeito" do seu navegador para acessar o site. Se o aviso de sessão aparecer, é só
refazer isso. Ele explica o que faltou.

- **Windows + Chrome/Edge:** esses dois protegem os cookies de um jeito que
  outros programas não conseguem ler. Use **Brave**, **Opera/Opera GX** ou
  **Vivaldi** para passar o desafio, ou use **Colar cookie** no aviso (o
  passo a passo aparece lá: `F12` → Application → Cookies → `cf_clearance`).
- **Windows, outros navegadores:** se o aviso disser que o navegador está
  travando o arquivo, feche ele por completo (inclusive da bandeja) e espere
  alguns segundos.

Ao baixar muitos capítulos, o site pode pedir um captcha do leitor. O app avisa qual
capítulo precisa; é só abrir ele no navegador e resolver.

</details>

### 3. Para desenvolvedores

Requisitos: <a href="https://go.dev/dl/" target="_blank" rel="noreferrer">Go</a> 1.27.5+,
<a href="https://bun.sh/" target="_blank" rel="noreferrer">Bun</a> e
<a href="https://nodejs.org/" target="_blank" rel="noreferrer">Node</a> (só para compilar o frontend).
No Windows, rode o `make` pelo Git Bash.

```bash
git clone https://github.com/pedrorcruzz/meu-manga.git
cd meu-manga
make
```

O `make` baixa as dependências (se precisar), compila o frontend, embute ele no
binário Go e sobe tudo em `http://localhost:8080`.

| Comando          | O que faz                                                          |
|------------------|--------------------------------------------------------------------|
| `make`           | Instala deps (se preciso), compila e sobe o app em segundo plano    |
| `make app`       | Compila e abre como o executável da release (com ícone na bandeja) |
| `make localhost` | Modo dev: backend + Vite com hot-reload em `:3000`                 |
| `make stop`      | Encerra tudo e libera as portas                                    |
| `make test`      | Roda os testes do backend                                          |
| `make package`   | Gera o pacote da release do seu sistema em `dist/`                 |

Cada push na `main` gera uma release automática pelo GitHub Actions (Windows,
macOS e Linux), com a versão do arquivo `VERSION`. A arquitetura está em
[docs/architecture.md](docs/architecture.md).

<br>

<p align="center">
  ⭐ <strong>Se o Meu Mangá te ajudou, deixa uma estrela no repositório!</strong> Ajuda muito o projeto a crescer. ⭐
</p>
