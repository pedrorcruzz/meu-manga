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
- **Download sem bloqueio**: baixa 1 capítulo por vez, com intervalo e uma pausa
  a cada lote, para o site não detectar "atividade incomum". Pode mandar baixar
  tudo e deixar rodando.
- **Configurações**: ajuste o ritmo dos downloads e ligue/desligue conectores.
  Tudo fica salvo, mesmo fechando o app.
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
- **App de verdade**: instalador com assistente no Windows, `.app` no macOS e
  AppImage no Linux, com ícone na bandeja para abrir e sair.

### 1. Download (recomendado)

Baixe a versão do seu sistema na página de
<a href="https://github.com/pedrorcruzz/meu-manga/releases/latest" target="_blank" rel="noreferrer"><strong>Releases</strong></a>.
Não precisa instalar Go, Node nem nada: é um programa só.

| Sistema | Arquivo | Como abrir |
|---|---|---|
| **Windows** | `MeuManga-…-windows-x64-setup.exe` | Dois cliques e siga o assistente |
| **macOS** (Apple Silicon e Intel) | `MeuManga-…-macos.dmg` | Abra o `.dmg` e arraste o **Meu Mangá** para **Aplicativos** |
| **Linux** | `MeuManga-…-linux-x86_64.AppImage` | Dê permissão de execução e dois cliques (ou use o `.tar.gz`) |

O app abre sozinho no navegador (`http://localhost:8080`) e fica com o ícone na
**bandeja do sistema** (na barra de menu, no Mac). O clique segue o padrão de cada
sistema:

| Sistema | Clique esquerdo | Clique direito |
|---|---|---|
| **macOS** | menu (**Abrir Meu Mangá** / **Encerrar**) | menu |
| **Windows** | abre o app | menu |
| **Linux** | depende do ambiente (no GNOME, o menu) | menu |

O ícone tem uma **bolinha de status**, e o menu mostra o mesmo estado em texto:

| Bolinha | Significa |
|---|---|
| 🟢 verde | rodando, Cloudflare ok, pode baixar |
| 🟡 amarela | verificação do Cloudflare pendente: abra o app e resolva |
| 🔴 vermelha | o site bloqueou o acesso por um tempo (o download espera e continua sozinho) |

No menu da bandeja também ficam:

- **Abrir pasta do app**: abre a pasta do Meu Mangá (veja abaixo).
- **Criar atalho na Área de Trabalho** (Windows): recria o atalho se você apagou.
  Se ele já existe, é substituído, nunca fica duplicado.

#### Instalador do Windows

O assistente instala **sem pedir administrador**, na sua pasta de usuário. Ele
mostra a licença, pergunta se você quer o atalho na Área de Trabalho (o do Menu
Iniciar sempre é criado) e, no fim, abre o app. Depois disso:

- **Atualizar:** baixe e rode o instalador da versão nova. Se o app estiver aberto,
  ele fecha sozinho. Histórico, configurações e sessão continuam.
- **Desinstalar:** em **Configurações → Aplicativos → Meu Mangá**. Ele pergunta se
  apaga também o histórico e as configurações. **Os mangás baixados nunca são
  apagados.**
- **Sem instalar:** use o `MeuManga-…-windows-x64-portatil.zip`. O `.exe` roda de
  onde você colocar e, na primeira vez, cria o atalho na Área de Trabalho.

#### Pasta do app

O banco (histórico e configurações, em SQLite), o log e a sessão ficam no lugar
padrão de cada sistema. No Windows, o programa instalado também fica nela:

| Sistema | Pasta |
|---|---|
| **Windows** | `%LOCALAPPDATA%\MeuManga` (`C:\Users\você\AppData\Local\MeuManga`) |
| **macOS** | `~/Library/Application Support/MeuManga` |
| **Linux** | `~/.local/share/meumanga` (ou `$XDG_DATA_HOME/meumanga`) |

Quem usava uma versão até a 0.2.6 (dados em `~/.meumanga`) tem tudo movido para a
pasta nova automaticamente na primeira vez que abre. Os mangás baixados continuam
em **Downloads** (ou na pasta que você escolher).

Se abrir o programa de novo com ele já rodando, ele só abre o navegador.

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

**Encerrar o programa:** pelo ícone na bandeja (**Encerrar**) ou pelo botão
**Encerrar** no canto superior direito do app. Os dois desligam tudo, liberam a
porta e fecham as abas do app que estiverem abertas (se o navegador não deixar
fechar, a aba mostra que o programa foi encerrado).

**Versão e atualização:** o topo do menu da bandeja, o rodapé do app e o fim das
Configurações mostram **Meu Mangá vX.Y.Z**. Clicar abre a página de versões
(Releases). Quando sai uma versão nova, os três avisam e levam direto para ela.
Basta instalar por cima: no Windows o instalador mostra a versão instalada e
pergunta se pode sobrescrever; no Mac, arraste para Aplicativos e confirme
**Substituir**; no Linux, use o AppImage novo. Ao abrir a versão nova, ela
encerra a antiga que ainda estiver aberta e assume o lugar.

**Desinstalar:** pela bandeja (**Desinstalar Meu Mangá…**) ou no fim das
**Configurações**. Os dois pedem confirmação, encerram o app e apagam o
programa, o histórico, as configurações e a sessão salva. Os mangás baixados
**não** são apagados. No Windows instalado pelo assistente, o app também sai de
"Aplicativos instalados".

### 2. Configurações

Clique na **engrenagem** no topo do app. Tudo o que você muda ali fica salvo e
continua valendo depois de fechar e abrir o app.

#### Ritmo dos downloads

Sites como o Sakura Mangás bloqueiam o acesso por um tempo quando recebem muitos
capítulos seguidos ("atividade incomum"). Para evitar isso, o app baixa **1
capítulo por vez**, em **todo o app** (mesmo que você clique em vários volumes ou
use "Refazer"), seguindo este ritmo:

| Ajuste | Padrão recomendado | O que faz |
|---|---|---|
| **Intervalo entre capítulos** | 8 s | Espera depois de cada capítulo |
| **Capítulos por lote** | 5 | Quantos seguidos antes da pausa longa (`0` = sem lotes) |
| **Pausa entre lotes** | 90 s | Descanso longo depois de cada lote |

- Os tempos ganham até 50% a mais, sorteados, para o acesso não parecer de robô.
- **Baixar todos demora, de propósito.** O app mostra uma estimativa antes de
  começar (ex.: 50 capítulos ≈ 50 min) e, durante o download, a contagem até o
  próximo capítulo ("intervalo" ou "pausa entre lotes").
- Se o site bloquear mesmo assim, o download **não para**: espera a liberação,
  continua sozinho e passa a ir mais devagar.
- A tela avisa quando você deixa o ritmo mais rápido que o recomendado, e
  **Restaurar padrão** volta para os valores da tabela.
- A mudança vale a partir do próximo capítulo, sem reiniciar.

#### Conectores

Lista os sites de onde o app busca e baixa, com um botão para ligar ou desligar
cada um, **Ativar todos / Desativar todos** e uma busca. Conector desativado some
da busca e não aceita downloads novos. Conectores novos, de versões futuras, já
chegam ligados.

### 3. Conectores

O Meu Mangá busca os mangás através de conectores. Cada site é um conector (dá
para desligar qualquer um em **Configurações**).

<details open>
<summary>🌸 <strong>Sakura Mangás</strong></summary>

<br>

Mangás em PT-BR. O site é protegido por Cloudflare, então de vez em quando é
preciso passar o desafio "Um momento…". Quando o aviso aparecer no topo do app:

- **Passar a verificação** (recomendado): abre uma janela do navegador só para o
  desafio. Passe o desafio, espere o Sakura Mangás abrir e clique em **Pronto, já
  passei** (ou feche a janela). Funciona com **qualquer navegador e sistema**,
  inclusive **Edge e Chrome no Windows**.
- **Abrir no meu navegador**: passe o desafio em
  <a href="https://sakuramangas.org/" target="_blank" rel="noreferrer">sakuramangas.org</a>
  no seu navegador e o app acha a verificação sozinho (Brave, Opera, Opera GX,
  Vivaldi, Arc, Dia, e Chrome/Edge fora do Windows). No Windows, o Chrome e o Edge
  não deixam o app ler: use **Passar a verificação**.
- **Colar cookie**: último recurso, com o passo a passo no próprio aviso (`F12` →
  Application → Cookies → `cf_clearance`).

Ao baixar muitos capítulos seguidos, o site bloqueia o acesso por um tempo. O app
já segue um ritmo para evitar isso (veja [Ritmo dos downloads](#ritmo-dos-downloads)).
Ele também pode pedir um captcha do leitor: o app avisa qual capítulo precisa, é só
abrir ele no navegador e resolver.

</details>

### 4. Para desenvolvedores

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

O ritmo também pode ser definido por variável de ambiente ao abrir o programa
(`MM_CHAPTER_DELAY_MS`, `MM_BATCH_SIZE`, `MM_BATCH_PAUSE_MS`), mas o que for salvo
em **Configurações** tem prioridade.

Cada push na `main` gera uma release automática pelo GitHub Actions (Windows,
macOS e Linux), com a versão do arquivo `VERSION`. A arquitetura está em
[docs/architecture.md](docs/architecture.md).

<br>

<p align="center">
  ⭐ <strong>Se o Meu Mangá te ajudou, deixa uma estrela no repositório!</strong> Ajuda muito o projeto a crescer. ⭐
</p>
