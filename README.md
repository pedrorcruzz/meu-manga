<p align="center">
  <img src="app/frontend/public/favicon.svg" width="120" alt="Meu Mangá" />
</p>

<h1 align="center">Meu Mangá</h1>

<p align="center">
  Baixador local de mangás em português e inglês, com interface web. Busque, monte volumes e baixe direto no seu computador.
</p>

> [!WARNING]
> **Sem versão para baixar no momento.**
>
> **O problema:** o conector antigo (Sakura Mangás) parou de funcionar, porque o site
> passou a cifrar as páginas, e foi removido. Os conectores atuais funcionam, mas o
> catálogo ficou pequeno: só 5 obras. Detalhes em [SAKURA.md](SAKURA.md).
>
> **O que está sendo feito:** estamos pesquisando os melhores conectores, em PT-BR e
> EN. A próxima versão sai quando o catálogo estiver melhor. Até lá, dá para
> [rodar pelo código](#4-para-desenvolvedores).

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
| ![Início, com o catálogo e o filtro de idioma](docs/screenshots/home.png) | ![Conectores, com os idiomas de cada um](docs/screenshots/conectores.png) |
| ![Página da obra](docs/screenshots/obra.png) | ![Ver & Editar volumes](docs/screenshots/ver-editar.png) |
| ![Meus Mangás, com a importação](docs/screenshots/biblioteca.png) | ![Editar capa por formato](docs/screenshots/capa-formato.png) |
| ![Preview das páginas de um capítulo](docs/screenshots/preview-capitulos.png) | ![Downloads](docs/screenshots/downloads.png) |

<br>

### Sobre

**Meu Mangá** é um app web local (roda na sua máquina) para baixar mangás de forma
organizada. Você busca a obra, vê os capítulos, monta volumes (inclusive com capa) e
baixa tudo em JPGs numerados, prontos pro seu leitor ou pro Kindle.

É um **programa só** para Windows, macOS e Linux: dois cliques, ele abre no navegador
e fica no ícone da bandeja até você sair.

### Recursos

- **Buscar e baixar** por conectores (um site = um conector), em JPGs numerados
  prontos pro leitor. Só entram fontes em que o autor ou a licença permite baixar.
- **Filtro de idioma**: veja tudo, só **PT-BR** ou só **EN**. O app lembra a escolha.
- **Idiomas por conector**: cada conector mostra se traz PT-BR, EN ou os dois, e dá
  para desligar um idioma só dele.
- **Importar os seus arquivos**: CBZ, ZIP e PDF escaneado que você já tem (ou
  comprou sem DRM) entram na biblioteca, prontos para montar volumes.
- **Downloads que não se perdem**: arquivo grande retoma de onde parou se a conexão
  cair. Pode mandar baixar tudo e deixar rodando.
- **Configurações**: ritmo dos downloads, conectores e idiomas. Tudo fica salvo,
  mesmo fechando o app.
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

> Nenhuma versão está publicada agora (veja o aviso no topo). As instruções abaixo valem
> para a próxima.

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
| 🟢 verde | rodando, pode baixar |
| 🔴 vermelha | um site pediu para esperar (o download aguarda e continua sozinho) |

No menu da bandeja também ficam:

- **Abrir pasta do app**: abre a pasta do Meu Mangá (veja abaixo).
- **Criar atalho na Área de Trabalho** (Windows): recria o atalho se você apagou.
  Se ele já existe, é substituído, nunca fica duplicado.

#### Instalador do Windows

O assistente instala **sem pedir administrador**, na sua pasta de usuário. Ele
mostra a licença, pergunta se você quer o atalho na Área de Trabalho (o do Menu
Iniciar sempre é criado) e, no fim, abre o app. Depois disso:

- **Atualizar:** baixe e rode o instalador da versão nova. Se o app estiver aberto,
  ele fecha sozinho. Histórico e configurações continuam.
- **Desinstalar:** em **Configurações → Aplicativos → Meu Mangá**. Ele pergunta se
  apaga também o histórico e as configurações. **Os mangás baixados nunca são
  apagados.**
- **Sem instalar:** use o `MeuManga-…-windows-x64-portatil.zip`. O `.exe` roda de
  onde você colocar e, na primeira vez, cria o atalho na Área de Trabalho.

#### Pasta do app

O banco (histórico e configurações, em SQLite) e o log ficam no lugar padrão de cada sistema. No Windows, o programa instalado também fica nela:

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
programa, o histórico e as configurações. Os mangás baixados
**não** são apagados. No Windows instalado pelo assistente, o app também sai de
"Aplicativos instalados".

### 2. Configurações

Clique na **engrenagem** no topo do app. Tudo o que você muda ali fica salvo e
continua valendo depois de fechar e abrir o app.

#### Ritmo dos downloads

Os sites dos conectores são de autores e de um arquivo público. Para não
sobrecarregar ninguém, o app baixa **1 capítulo por vez**, em **todo o app** (mesmo
que você clique em vários volumes ou use "Refazer"), seguindo este ritmo:

| Ajuste | Padrão recomendado | O que faz |
|---|---|---|
| **Intervalo entre capítulos** | 3 s | Espera depois de cada capítulo |
| **Capítulos por lote** | 10 | Quantos seguidos antes da pausa longa (`0` = sem lotes) |
| **Pausa entre lotes** | 20 s | Descanso longo depois de cada lote |

- Os tempos ganham até 50% a mais, sorteados.
- O app mostra uma estimativa antes de começar e, durante o download, a contagem
  até o próximo capítulo ("intervalo" ou "pausa entre lotes"). Quando os arquivos
  são grandes, mostra o tamanho total.
- Se um site pedir para esperar, o download **não para**: aguarda, continua sozinho
  e passa a ir mais devagar.
- A tela avisa quando você deixa o ritmo mais rápido que o recomendado, e
  **Restaurar padrão** volta para os valores da tabela.
- A mudança vale a partir do próximo capítulo, sem reiniciar.

#### Conectores

Lista as fontes de onde o app busca e baixa. Cada uma mostra se traz **PT-BR**,
**EN** ou **os dois**, e você pode:

- **desligar o conector inteiro** no botão da direita;
- **desligar só um idioma** clicando nele. Exemplo: o Pepper&Carrot traz os dois; com
  o EN desligado, dele só aparece a edição em português.

O que está desligado some da busca e não aceita downloads novos (o que já está na
fila termina). Também há busca, filtro por idioma e **Ativar todos / Desativar
todos**. Conectores e idiomas novos, de versões futuras, já chegam ligados.

### 3. Conectores

| Conector | PT-BR | EN | O que tem |
|---|:--:|:--:|---|
| 🩺 **Shuho Sato (site oficial)** | | ✅ | *Give My Regards to Black Jack*, 13 volumes |
| 🏛️ **Internet Archive (seleção)** | ✅ | ✅ | *Aturá Camuirá* (PT-BR) e *Ubunchu!* (EN) |
| 🥕 **Pepper&Carrot** | ✅ | ✅ | A webcomic completa, nos dois idiomas |

**Por que não tem One Piece, Naruto e afins?** Porque nenhum site pode distribuir
esses mangás de graça para baixar: as editoras não autorizam. O app só traz obras que
o autor liberou. Para as outras, compre a edição digital **sem DRM** e use a
[importação](#importar-os-seus-arquivos).

<details open>
<summary>🩺 <strong>Shuho Sato (site oficial)</strong> · EN</summary>

<br>

**Give My Regards to Black Jack**, de **SHUHO SATO**: mangá seinen médico, completo
em 13 volumes. O autor liberou a cópia e a redistribuição, até comercial, no
<a href="https://densho810.com/free/" target="_blank" rel="noreferrer">site dele</a>,
desde que o título e o nome dele fiquem como estão.

Cada volume é um capítulo no app e tem de 360 a 480 MB (páginas em alta qualidade).
O site não é rápido: um volume pode levar uns 15 minutos. As páginas vão aparecendo
conforme baixam, e se a conexão cair o app continua de onde parou.

</details>

<details>
<summary>🏛️ <strong>Internet Archive (seleção)</strong> · PT-BR e EN</summary>

<br>

- **Aturá Camuirá: A Olho da Morte** (PT-BR), de **Evaristo Ramos**: HQ brasileira de
  terror, CC BY-NC-ND 4.0. Contém violência. Os posfácios em texto não entram: leia
  na página da obra.
- **Ubunchu!** (EN), de **Hiroshi Seo**: comédia escolar sobre Linux, 7 capítulos,
  CC BY-NC.

Não é uma busca aberta no Internet Archive, de propósito: muita coisa lá está marcada
como livre sem ser. Cada obra desta lista teve a licença conferida.

</details>

<details>
<summary>🥕 <strong>Pepper&Carrot</strong> · PT-BR e EN</summary>

<br>

A webcomic de fantasia de **David Revoy**, CC BY 4.0, direto do
<a href="https://www.peppercarrot.com/" target="_blank" rel="noreferrer">site oficial</a>,
em alta resolução. São 39 episódios nos dois idiomas, e os novos aparecem sozinhos.

</details>

#### Importar os seus arquivos

Em **Meus Mangás**, clique em **Importar meus arquivos** (ou arraste para lá):

- aceita **CBZ**, **ZIP** com imagens ou PDFs, e **PDF escaneado** (em que cada página
  é uma imagem);
- cada arquivo vira um capítulo. O número é sugerido pelo nome do arquivo e dá para
  corrigir antes;
- num PDF, páginas só de texto (posfácio, créditos) ficam de fora, e o app avisa
  quantas foram;
- nunca sobrescreve um capítulo que já existe.

Depois é igual aos downloads: montar volumes, trocar capa, reordenar páginas. CBR não
é aceito: converta para CBZ.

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
