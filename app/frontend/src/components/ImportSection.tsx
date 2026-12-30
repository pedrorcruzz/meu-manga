// Importa arquivos do próprio usuário (CBZ, ZIP ou PDF escaneado) para a
// biblioteca, no mesmo formato dos downloads. Cada arquivo vira um capítulo.

import { useRef, useState } from 'react'
import { CheckCircle2, FileUp, Loader2, X, XCircle } from 'lucide-react'
import { api } from '~/api/client'

interface Item {
  key: number
  file: File
  chapter: string
  state: 'ready' | 'sending' | 'done' | 'error'
  detail?: string
}

/** Nº do capítulo no nome: "Cap 12", "c012", senão o último número; "" se não há. */
export function chapterFromName(name: string): string {
  const base = name.replace(/\.[^.]+$/, '')
  const m =
    base.match(/(?:cap[ií]tulo|chapter|cap|ch|c)[\s._-]*(\d+(?:\.\d+)?)/i) ??
    base.match(/(\d+(?:\.\d+)?)(?!.*\d)/)
  return m ? String(parseFloat(m[1])) : ''
}

const input =
  'rounded-lg border border-neutral-800 bg-neutral-950/60 px-3 py-2 text-sm placeholder:text-neutral-600 focus:border-neutral-600 focus:outline-none'

let nextKey = 0

export function ImportSection({ onImported }: { onImported: () => void }) {
  const [items, setItems] = useState<Item[]>([])
  const [title, setTitle] = useState('')
  const [volume, setVolume] = useState('')
  const [busy, setBusy] = useState(false)
  const [over, setOver] = useState(false)
  const picker = useRef<HTMLInputElement>(null)

  function add(files: FileList | null) {
    const list = Array.from(files ?? []).filter((f) =>
      /\.(cbz|zip|pdf)$/i.test(f.name),
    )
    setItems((prev) => [
      ...prev.filter((i) => i.state !== 'done'),
      ...list.map((file, i) => ({
        key: nextKey++,
        file,
        chapter:
          chapterFromName(file.name) || String(prev.length + i + 1),
        state: 'ready' as const,
      })),
    ])
  }

  const patch = (key: number, p: Partial<Item>) =>
    setItems((prev) => prev.map((i) => (i.key === key ? { ...i, ...p } : i)))

  const todo = items.filter((i) => i.state !== 'done')
  const numbers = todo.map((i) => i.chapter.trim())
  const repeated = new Set(numbers).size !== numbers.length
  const ready =
    title.trim() !== '' && todo.length > 0 && !repeated && !numbers.includes('')

  async function run() {
    setBusy(true)
    for (const item of todo) {
      patch(item.key, { state: 'sending', detail: undefined })
      try {
        const { pages, skipped } = await api.importFile(
          { title: title.trim(), volume: volume.trim(), chapter: item.chapter.trim() },
          item.file,
        )
        patch(item.key, { state: 'done', 
          detail:
            `${String(pages)} páginas` +
            (skipped > 0
              ? ` · ${String(skipped)} só de texto ${skipped === 1 ? 'ficou' : 'ficaram'} de fora`
              : ''),
        })
      } catch (e) {
        patch(item.key, {
          state: 'error',
          detail: e instanceof Error ? e.message : String(e),
        })
      }
    }
    setBusy(false)
    onImported()
  }

  return (
    <section className="space-y-3 rounded-xl border border-neutral-800 bg-neutral-900/50 p-4">
      <button
        type="button"
        disabled={busy}
        onClick={() => picker.current?.click()}
        onDragOver={(e) => {
          e.preventDefault()
          setOver(true)
        }}
        onDragLeave={() => setOver(false)}
        onDrop={(e) => {
          e.preventDefault()
          setOver(false)
          if (!busy) add(e.dataTransfer.files)
        }}
        className={`flex w-full flex-col items-center gap-1 rounded-lg border border-dashed px-4 py-5 transition-colors disabled:opacity-50 ${
          over
            ? 'border-violet-500 bg-violet-950/30'
            : 'border-neutral-700 hover:border-neutral-500 hover:bg-neutral-900'
        }`}
      >
        <FileUp size={18} className="text-violet-400/80" aria-hidden="true" />
        <span className="text-sm font-medium text-neutral-200">
          Importar meus arquivos
        </span>
        <span className="text-xs text-neutral-500">
          Clique ou arraste CBZ, ZIP ou PDF escaneado. Cada arquivo vira um
          capítulo.
        </span>
      </button>
      <input
        ref={picker}
        type="file"
        multiple
        accept=".cbz,.zip,.pdf"
        className="hidden"
        aria-label="Arquivos para importar"
        onChange={(e) => {
          add(e.target.files)
          e.target.value = ''
        }}
      />

      {items.length > 0 && (
        <>
          <div className="flex flex-wrap gap-2">
            <input
              value={title}
              onChange={(e) => setTitle(e.target.value)}
              disabled={busy}
              placeholder="Nome da obra"
              aria-label="Nome da obra"
              className={`${input} min-w-[12rem] flex-1`}
            />
            <input
              value={volume}
              onChange={(e) => setVolume(e.target.value)}
              disabled={busy}
              placeholder="Volume (opcional), ex.: 001"
              aria-label="Volume (opcional)"
              className={`${input} w-56`}
            />
          </div>
          <ul className="retro-scroll max-h-64 divide-y divide-neutral-800/70 overflow-y-auto rounded-lg border border-neutral-800">
            {items.map((i) => (
              <li key={i.key} className="flex items-center gap-3 px-3 py-2">
                <ItemIcon state={i.state} />
                <div className="min-w-0 flex-1">
                  <p className="truncate text-xs text-neutral-200">
                    {i.file.name}
                  </p>
                  {i.detail && (
                    <p
                      className={`text-[11px] ${i.state === 'error' ? 'text-red-400' : 'text-neutral-500'}`}
                    >
                      {i.detail}
                    </p>
                  )}
                </div>
                <label className="flex items-center gap-1.5 font-mono text-[11px] text-neutral-500">
                  Cap.
                  <input
                    value={i.chapter}
                    disabled={busy || i.state === 'done'}
                    onChange={(e) => patch(i.key, { chapter: e.target.value })}
                    className="w-14 rounded border border-neutral-800 bg-neutral-950/60 px-1.5 py-1 text-center text-neutral-200 focus:border-neutral-600 focus:outline-none disabled:opacity-60"
                  />
                </label>
                <button
                  type="button"
                  disabled={busy}
                  onClick={() =>
                    setItems((prev) => prev.filter((x) => x.key !== i.key))
                  }
                  aria-label={`Tirar ${i.file.name} da lista`}
                  className="text-neutral-600 transition-colors hover:text-neutral-300 disabled:opacity-30"
                >
                  <X size={14} />
                </button>
              </li>
            ))}
          </ul>
          {repeated && (
            <p className="text-xs text-amber-300">
              Há capítulos com o mesmo número: mude um deles.
            </p>
          )}
          {todo.length > 0 && (
          <button
            type="button"
            onClick={() => void run()}
            disabled={!ready || busy}
            className="flex items-center gap-1.5 rounded-lg bg-violet-600 px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-violet-500 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {busy && (
              <Loader2 size={14} className="animate-spin" aria-hidden="true" />
            )}
            {busy
              ? 'Importando…'
              : `Importar ${String(todo.length)} arquivo${todo.length === 1 ? '' : 's'}`}
          </button>
          )}
        </>
      )}
    </section>
  )
}

function ItemIcon({ state }: { state: Item['state'] }) {
  if (state === 'sending')
    return <Loader2 size={14} className="shrink-0 animate-spin text-sky-400" />
  if (state === 'done')
    return <CheckCircle2 size={14} className="shrink-0 text-emerald-400" />
  if (state === 'error')
    return <XCircle size={14} className="shrink-0 text-red-400" />
  return <FileUp size={14} className="shrink-0 text-neutral-600" />
}
