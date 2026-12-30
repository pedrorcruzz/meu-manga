// Gera os ícones do menu da bandeja (app/backend/assets/menu/*.png) a partir
// dos ícones Lucide que a UI já usa (app/frontend/node_modules/lucide-react).
// Glifo preto com transparência, em 16 e 32 px; o app recolore por sistema
// (template no macOS, cinza no Windows/Linux).
// Uso: (cd app/frontend && bun install) && node scripts/tray-icons.mjs
// Requer rsvg-convert (librsvg).
import { execFileSync } from 'node:child_process'
import { writeFileSync, mkdirSync } from 'node:fs'
import { dirname, join } from 'node:path'
import { fileURLToPath, pathToFileURL } from 'node:url'

const root = join(dirname(fileURLToPath(import.meta.url)), '..')
const icons = join(root, 'app/frontend/node_modules/lucide-react/dist/esm/icons')
const out = join(root, 'app/backend/assets/menu')
mkdirSync(out, { recursive: true })

// nome no app → ícone Lucide
const map = {
  open: 'book-open',
  shortcut: 'monitor-down',
  folder: 'folder-open',
  uninstall: 'trash',
  quit: 'power',
}

const attrs = (o) =>
  Object.entries(o)
    .filter(([k]) => k !== 'key')
    .map(([k, v]) => `${k}="${v}"`)
    .join(' ')

for (const [name, lucide] of Object.entries(map)) {
  const { __iconData } = await import(pathToFileURL(join(icons, `${lucide}.mjs`)).href)
  const body = __iconData.node.map(([tag, a]) => `<${tag} ${attrs(a)}/>`).join('')
  const svg = `<svg xmlns="http://www.w3.org/2000/svg" viewBox="0 0 24 24" fill="none" stroke="#000" stroke-width="2" stroke-linecap="round" stroke-linejoin="round">${body}</svg>`
  for (const px of [16, 32]) {
    const png = execFileSync('rsvg-convert', ['-w', String(px), '-h', String(px)], { input: svg })
    writeFileSync(join(out, `${name}-${px}.png`), png)
  }
  console.log(`✓ ${name} (${lucide})`)
}
