// Início: busca + catálogo dos conectores ativos, com filtro de idioma. Sem
// busca, mostra o catálogo inteiro.

import { createFileRoute, Link } from '@tanstack/react-router'
import { useEffect, useRef, useState } from 'react'
import { BookOpen, ChevronRight, FileUp, Loader2, Search, X } from 'lucide-react'
import { api, type SearchResult } from '~/api/client'
import { LanguageBadge } from '~/components/LanguageBadge'
import { LANG_IDS, LANGS, type Lang } from '~/lib/languages'
import { thumbSrc } from '~/utils/img'

export const Route = createFileRoute('/')({
  component: SearchPage,
})

const DEBOUNCE_MS = 250
const LANG_KEY = 'meu-manga:idioma'

type LangFilter = Lang | 'all'

function loadLang(): LangFilter {
  if (typeof window === 'undefined') return 'all'
  const v = window.localStorage.getItem(LANG_KEY)
  return LANG_IDS.includes(v as Lang) ? (v as Lang) : 'all'
}

function SearchPage() {
  const [query, setQuery] = useState('')
  const [lang, setLang] = useState<LangFilter>('all')
  const [results, setResults] = useState<SearchResult[] | null>(null)
  const [loading, setLoading] = useState(true)
  // conectores que falharam nesta busca (os outros continuam aparecendo)
  const [failed, setFailed] = useState<string[]>([])
  const [error, setError] = useState<string | null>(null)
  const [noSources, setNoSources] = useState(false)
  const first = useRef(true)

  // lido depois de montar: o HTML inicial é estático
  useEffect(() => setLang(loadLang()), [])

  function pickLang(l: LangFilter) {
    setLang(l)
    window.localStorage.setItem(LANG_KEY, l)
  }

  useEffect(() => {
    let alive = true // descarta resposta de uma busca antiga
    const run = async () => {
      setLoading(true)
      setError(null)
      try {
        const sources = await api.sources()
        const settled = await Promise.allSettled(
          sources.map((s) => api.search(s.id, query.trim())),
        )
        if (!alive) return
        setNoSources(sources.length === 0)
        setFailed(
          sources
            .filter((_, i) => settled[i].status === 'rejected')
            .map((s) => s.name),
        )
        setResults(
          settled.flatMap((x) => (x.status === 'fulfilled' ? x.value : [])),
        )
      } catch (err) {
        if (alive) setError(err instanceof Error ? err.message : String(err))
      } finally {
        if (alive) setLoading(false)
      }
    }
    const t = setTimeout(() => void run(), first.current ? 0 : DEBOUNCE_MS)
    first.current = false
    return () => {
      alive = false
      clearTimeout(t)
    }
  }, [query])

  const all = results ?? []
  const count = (l: LangFilter) =>
    l === 'all' ? all.length : all.filter((m) => m.language === l).length
  const shown = all
    .filter((m) => lang === 'all' || m.language === lang)
    .sort((a, b) => a.title.localeCompare(b.title, 'pt-BR'))

  return (
    <div className="relative -mx-4 -my-6 flex flex-1 flex-col items-center gap-8 overflow-hidden px-4 pb-10 pt-14">
      <div
        className="retro-grid pointer-events-none absolute inset-0"
        aria-hidden="true"
      />

      <div className="relative text-center">
        <p className="retro-title mb-3 inline-flex items-center gap-1 text-xs uppercase tracking-[0.4em] text-neutral-500">
          <ChevronRight size={11} aria-hidden="true" />
          INSERIR MANGÁ
        </p>
        <h1 className="retro-title retro-cursor bg-gradient-to-b from-white to-neutral-400 bg-clip-text text-5xl font-bold uppercase tracking-[0.15em] text-transparent sm:text-6xl">
          Meu Mangá
        </h1>
        <p className="mt-4 font-mono text-sm text-neutral-500">
          busque · baixe · monte volumes
        </p>
      </div>

      <div className="relative w-full max-w-xl space-y-3">
        <div className="relative">
          <Search
            size={18}
            className="pointer-events-none absolute left-4 top-1/2 -translate-y-1/2 text-neutral-500"
            aria-hidden="true"
          />
          <input
            autoFocus
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar por título ou autor…"
            aria-label="Buscar mangá"
            className="w-full rounded-xl border border-neutral-800 bg-neutral-900 py-3 pl-11 pr-11 outline-none placeholder:text-neutral-500 focus:border-neutral-600"
          />
          {loading ? (
            <Loader2
              size={18}
              className="absolute right-4 top-1/2 -translate-y-1/2 animate-spin text-neutral-500"
              aria-hidden="true"
            />
          ) : (
            query && (
              <button
                type="button"
                onClick={() => setQuery('')}
                aria-label="Limpar busca"
                className="absolute right-3 top-1/2 -translate-y-1/2 rounded p-1 text-neutral-500 transition-colors hover:text-neutral-200"
              >
                <X size={16} />
              </button>
            )
          )}
        </div>
        <LanguageFilter value={lang} onChange={pickLang} count={count} />
      </div>

      <div className="relative w-full space-y-4">
        {error && (
          <p className="text-center text-sm text-red-400">{error}</p>
        )}
        {failed.length > 0 && (
          <p className="text-center text-sm text-amber-300">
            Não consegui buscar em: {failed.join(', ')}.
          </p>
        )}
        {noSources ? (
          <p className="text-center text-sm text-amber-300">
            Nenhum conector ativo.{' '}
            <Link
              to="/configuracoes"
              className="underline underline-offset-2 hover:text-amber-100"
            >
              Ative um em Configurações
            </Link>
            .
          </p>
        ) : (
          results &&
          shown.length === 0 && (
            <p className="py-6 text-center text-sm text-neutral-500">
              {query.trim()
                ? `Nada encontrado para “${query.trim()}”`
                : 'Nenhuma obra'}
              {lang !== 'all' && ` em ${LANGS[lang].name.toLowerCase()}`}.
              {lang !== 'all' && all.length > 0 && (
                <button
                  type="button"
                  onClick={() => pickLang('all')}
                  className="ml-1.5 text-neutral-300 underline underline-offset-2 hover:text-white"
                >
                  Ver nos outros idiomas ({all.length})
                </button>
              )}
            </p>
          )
        )}

        <div className="grid gap-3 sm:grid-cols-2">
          {shown.map((m) => (
            <WorkCard key={`${m.source}-${m.slug}`} manga={m} />
          ))}
        </div>

        <Link
          to="/pasta"
          className="flex items-center justify-center gap-2 rounded-xl border border-dashed border-neutral-800 bg-neutral-950/60 px-4 py-3 text-sm text-neutral-500 transition-colors hover:border-neutral-600 hover:text-neutral-200"
        >
          <FileUp size={15} aria-hidden="true" />
          Já tem o mangá em CBZ ou PDF? Importe para a sua biblioteca
        </Link>
      </div>
    </div>
  )
}

function LanguageFilter({
  value,
  onChange,
  count,
}: {
  value: LangFilter
  onChange: (l: LangFilter) => void
  count: (l: LangFilter) => number
}) {
  const options: { id: LangFilter; label: string; on: string }[] = [
    { id: 'all', label: 'Todos', on: 'bg-neutral-700 text-white' },
    { id: 'pt-BR', label: 'PT-BR', on: 'bg-emerald-600/25 text-emerald-200' },
    { id: 'en', label: 'EN', on: 'bg-sky-600/25 text-sky-200' },
  ]
  return (
    <div
      role="group"
      aria-label="Filtrar por idioma"
      className="mx-auto flex w-fit gap-1 rounded-xl border border-neutral-800 bg-neutral-900/80 p-1"
    >
      {options.map((o) => (
        <button
          key={o.id}
          type="button"
          aria-pressed={value === o.id}
          onClick={() => onChange(o.id)}
          className={`flex items-center gap-2 rounded-lg px-4 py-1.5 font-mono text-xs font-semibold transition-colors ${
            value === o.id
              ? o.on
              : 'text-neutral-500 hover:bg-neutral-800 hover:text-neutral-200'
          }`}
        >
          {o.label}
          <span className="tabular-nums opacity-60">{count(o.id)}</span>
        </button>
      ))}
    </div>
  )
}

function WorkCard({ manga }: { manga: SearchResult }) {
  const meta = [manga.demographic, manga.year || '', manga.status].filter(
    Boolean,
  )
  return (
    <Link
      to="/obra/$source/$slug"
      params={{ source: manga.source, slug: manga.slug }}
      className="group flex gap-4 rounded-xl border border-neutral-800 bg-neutral-900/70 p-3 transition-colors hover:border-neutral-600 hover:bg-neutral-900"
    >
      <div className="relative flex h-36 w-24 shrink-0 items-center justify-center overflow-hidden rounded-lg bg-gradient-to-br from-neutral-800 to-neutral-950">
        <BookOpen size={20} className="text-neutral-700" aria-hidden="true" />
        <img
          src={thumbSrc(manga.thumbUrl)}
          alt=""
          loading="lazy"
          referrerPolicy="no-referrer"
          className="absolute inset-0 h-full w-full object-cover transition-transform duration-300 group-hover:scale-105"
          onError={(e) => (e.currentTarget.style.display = 'none')}
        />
      </div>
      <div className="flex min-w-0 flex-1 flex-col gap-1.5">
        <div className="flex items-start justify-between gap-2">
          <h2 className="text-sm font-semibold leading-snug text-neutral-100">
            {manga.title}
          </h2>
          <LanguageBadge lang={manga.language} />
        </div>
        <p className="truncate text-xs text-neutral-400">{manga.author}</p>
        <p className="line-clamp-3 text-xs leading-relaxed text-neutral-500">
          {manga.synopsis}
        </p>
        <p className="mt-auto truncate font-mono text-[10px] text-neutral-600">
          {[...meta, manga.license].join(' · ')}
        </p>
      </div>
    </Link>
  )
}
