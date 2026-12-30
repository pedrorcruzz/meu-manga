// Idiomas das obras (espelha domain.LangPT / domain.LangEN).

export type Lang = 'pt-BR' | 'en'

export const LANGS: Record<Lang, { short: string; name: string; badge: string }> = {
  'pt-BR': {
    short: 'PT-BR',
    name: 'Português',
    badge: 'border-emerald-700/50 bg-emerald-950/80 text-emerald-300',
  },
  en: {
    short: 'EN',
    name: 'Inglês',
    badge: 'border-sky-700/50 bg-sky-950/80 text-sky-300',
  },
}

export const LANG_IDS = Object.keys(LANGS) as Lang[]
