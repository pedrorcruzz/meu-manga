// Selo do idioma de uma obra ou conector.

import { LANGS, type Lang } from '~/lib/languages'

export function LanguageBadge({ lang }: { lang: Lang }) {
  const info = LANGS[lang]
  if (!info) return null
  return (
    <span
      title={info.name}
      className={`shrink-0 rounded border px-1.5 py-0.5 font-mono text-[10px] font-semibold leading-none ${info.badge}`}
    >
      {info.short}
    </span>
  )
}
