// Base pública de cada site, usada pra montar URLs de thumbnail relativas.
const SOURCE_BASE: Record<string, string> = {
  sakura: 'https://sakuramangas.org',
}

// thumbSrc resolve a URL da capa. Thumbnails do Sakura carregam direto do site,
// no navegador que já tem o cookie do Cloudflare.
export function thumbSrc(source: string, url: string): string {
  if (!url) return ''
  if (url.startsWith('http')) return url
  const base = SOURCE_BASE[source] ?? ''
  return base + url
}
