# Sakura Mangás: por que o conector saiu

Registro do que mudou no site e da decisão de remover o conector.
Situação em 30/12/2026.

## O que o site mudou

| Parte | Antes | Agora | Efeito no app |
|---|---|---|---|
| Lista de capítulos | No HTML comum da página | Em uma área isolada da página, que o app não lia | Vinham **0 capítulos**, sem erro |
| Páginas do capítulo | Imagem pronta (`001.jpg`) | Arquivo cifrado (`001.bin`), aberto só pelo leitor do site | Download com **0 páginas** |

São dois problemas separados. O Cloudflare, o cookie e o Windows não eram a causa.

## O que foi testado

- **Lista:** uma correção trouxe de volta só os 10 capítulos mais recentes. O
  "ver mais" não carregou o resto, e a causa não foi descoberta.
- **Download:** nos testes, nenhuma página baixou, porque o que chega é o arquivo
  cifrado.

A correção da lista foi descartada junto com o conector: sem as páginas, ela não
resolvia.

## Decisão

A cifra existe para impedir a cópia das páginas. O projeto não quebra essa proteção
nem captura as imagens abertas no leitor, e por isso este arquivo não descreve como a
cifra funciona. O conector foi removido por completo.

## Quando reavaliar

O conector pode voltar se o site passar a oferecer download ou uma API pública, com
autorização. Os critérios para fontes novas estão em
[docs/architecture.md](docs/architecture.md#which-sites-qualify).
