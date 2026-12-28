// Banner app-wide que aparece quando a sessão Cloudflare está inválida.
// Renderizado acima do <main> em __root.tsx via SessionProvider.

import { useEffect, useState } from 'react'
import {
  AppWindow,
  ArrowRight,
  Check,
  ChevronDown,
  Loader2,
} from 'lucide-react'
import { api } from '~/api/client'
import { useSessionContext } from '~/context/session'

export function CloudflareBanner() {
  const { session, valid, justBecameValid, loading, refresh } =
    useSessionContext()
  const reason = session?.reason
  // Motivos em que dá pra ajudar com uma dica específica (o backend explica).
  const showDetail = !!reason && reason !== 'no_cookie' && reason !== 'ok'
  // Sem saída pelo navegador (Chrome/Edge no Windows): já abre o "colar cookie".
  const [manualOpen, setManualOpen] = useState(false)
  useEffect(() => {
    if (reason === 'app_bound' || reason === 'manual_bad') setManualOpen(true)
  }, [reason])

  // true depois que o usuário clica para resolver no Navegador: mostramos um
  // estado de "aguardando/verificando" e checamos com mais frequência, para
  // ele não precisar ficar clicando em "Verificar de novo".
  const [awaiting, setAwaiting] = useState(false)

  // Enquanto aguarda, reverifica a cada 4 s (além do polling normal e do foco).
  useEffect(() => {
    if (!awaiting) return
    const id = setInterval(refresh, 4000)
    return () => clearInterval(id)
  }, [awaiting, refresh])

  // "Resolver numa janela do app": o backend abre o navegador numa janela
  // normal; o usuário passa o desafio e clica em Pronto (ou fecha a janela).
  // Funciona com qualquer navegador, inclusive Edge/Chrome no Windows, cujos
  // cookies o app não consegue ler do disco.
  const [solving, setSolving] = useState(false)
  const [finishing, setFinishing] = useState(false)
  const [solveError, setSolveError] = useState<string | null>(null)

  async function solveInWindow() {
    setSolving(true)
    setFinishing(false)
    setSolveError(null)
    try {
      await api.solveSession()
    } catch (e) {
      setSolveError(e instanceof Error ? e.message : String(e))
    } finally {
      setSolving(false)
      setFinishing(false)
      refresh()
    }
  }

  async function finishSolve() {
    setFinishing(true)
    await api.solveSessionDone().catch(() => {})
  }

  // Sessão voltou a valer: encerra o estado de espera.
  useEffect(() => {
    if (valid === true) setAwaiting(false)
  }, [valid])

  // Flash verde temporário quando a sessão volta a ser válida
  if (justBecameValid) {
    return (
      <div className="border-b border-emerald-800 bg-emerald-950 px-4 py-2.5">
        <div className="mx-auto flex max-w-5xl items-center gap-2 text-sm text-emerald-300">
          <Check size={14} aria-hidden="true" />
          <span>Sessão ok - tudo certo para baixar!</span>
        </div>
      </div>
    )
  }

  // Banner só aparece quando sabemos que é inválido (valid === false)
  if (valid !== false) return null

  return (
    <div className="border-b border-amber-800/60 bg-amber-950/40 px-4 py-3">
      <div className="mx-auto flex max-w-5xl flex-wrap items-center gap-3">
        <p className="flex flex-1 items-center gap-2 text-sm text-amber-200">
          {solving ? (
            <>
              <Loader2
                size={14}
                className="shrink-0 animate-spin"
                aria-hidden="true"
              />
              <span>
                {finishing ? (
                  <span className="font-semibold">Lendo a verificação…</span>
                ) : (
                  <>
                    <span className="font-semibold">
                      Abrimos uma janela do navegador.
                    </span>{' '}
                    Passe o desafio, espere o site abrir e clique em{' '}
                    <span className="font-semibold">Pronto</span> (ou feche a
                    janela).
                  </>
                )}
              </span>
            </>
          ) : awaiting ? (
            <>
              <Loader2
                size={14}
                className="shrink-0 animate-spin"
                aria-hidden="true"
              />
              <span>
                <span className="font-semibold">
                  Detectando sua verificação…
                </span>{' '}
                se você já resolveu no Navegador, é só aguardar alguns segundos.
                Nosso sistema capta sozinho, não precisa clicar de novo.
              </span>
            </>
          ) : loading ? (
            <>
              <Loader2
                size={14}
                className="shrink-0 animate-spin"
                aria-hidden="true"
              />
              <span>
                <span className="font-semibold">Verificando sua sessão…</span>{' '}
                aguarde um instante.
              </span>
            </>
          ) : (
            <span>
              <span className="font-semibold">
                Verificação Cloudflare pendente
              </span>{' '}
              - resolva o desafio numa janela do app (firewall do site, não o
              captcha do leitor). O download volta sozinho.
            </span>
          )}
        </p>
        <div className="flex shrink-0 flex-wrap gap-2">
          {solving ? (
            <button
              type="button"
              onClick={() => void finishSolve()}
              disabled={finishing}
              className="inline-flex items-center gap-1.5 rounded-md bg-amber-500 px-4 py-1.5 text-sm font-semibold text-zinc-900 hover:bg-amber-400 active:bg-amber-600 disabled:opacity-60"
            >
              <Check size={14} aria-hidden="true" />
              Pronto, já passei
            </button>
          ) : (
            <button
              type="button"
              onClick={() => void solveInWindow()}
              title="Abre uma janela do navegador só para o desafio. Funciona com qualquer navegador, inclusive Edge e Chrome no Windows."
              className="inline-flex items-center gap-1.5 rounded-md bg-amber-500 px-4 py-1.5 text-sm font-semibold text-zinc-900 hover:bg-amber-400 active:bg-amber-600"
            >
              <AppWindow size={14} aria-hidden="true" />
              Resolver numa janela do app
            </button>
          )}
          <a
            href="https://sakuramangas.org/"
            target="_blank"
            rel="noreferrer"
            onClick={() => setAwaiting(true)}
            className="inline-flex cursor-pointer items-center gap-1.5 rounded-md border border-amber-700 px-3 py-1.5 text-sm text-amber-300 hover:bg-amber-900"
          >
            Usar meu navegador
            <ArrowRight size={14} aria-hidden="true" />
          </a>
          <button
            type="button"
            onClick={refresh}
            disabled={loading}
            className="inline-flex items-center gap-1.5 rounded-md border border-amber-700 px-3 py-1.5 text-sm text-amber-300 hover:bg-amber-900 disabled:opacity-50"
          >
            {loading && (
              <Loader2 size={13} className="animate-spin" aria-hidden="true" />
            )}
            {loading ? 'Verificando…' : 'Verificar de novo'}
          </button>
          <button
            type="button"
            onClick={() => setManualOpen((o) => !o)}
            aria-expanded={manualOpen}
            className="inline-flex items-center gap-1 rounded-md px-2 py-1.5 text-sm text-amber-400/80 hover:text-amber-300"
          >
            Colar cookie
            <ChevronDown
              size={13}
              aria-hidden="true"
              className={manualOpen ? 'rotate-180 transition' : 'transition'}
            />
          </button>
        </div>
        {solveError && (
          <p className="w-full text-xs text-red-300">{solveError}</p>
        )}
        {showDetail && session && !solving && (
          <p className="w-full text-xs text-amber-300/80">{session.detail}</p>
        )}
        {manualOpen && (
          <ManualCookie manual={!!session?.manual} onDone={refresh} />
        )}
      </div>
    </div>
  )
}

/**
 * Alternativa quando o app não consegue ler o cookie do navegador (ex.: Chrome
 * no Windows, que protege os cookies). O usuário copia o cf_clearance no DevTools
 * e cola aqui; o UA vai junto (o cookie só vale com o UA de quem resolveu).
 */
function ManualCookie({
  manual,
  onDone,
}: {
  manual: boolean
  onDone: () => void
}) {
  const [value, setValue] = useState('')
  const [busy, setBusy] = useState(false)
  const [error, setError] = useState<string | null>(null)

  async function save() {
    setBusy(true)
    setError(null)
    try {
      await api.setManualSession(value, navigator.userAgent)
      setValue('')
      onDone()
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e))
    } finally {
      setBusy(false)
    }
  }

  async function clear() {
    setBusy(true)
    try {
      await api.clearManualSession()
      onDone()
    } finally {
      setBusy(false)
    }
  }

  return (
    <div className="w-full rounded-md border border-amber-800/50 bg-amber-950/40 p-3 text-xs text-amber-200/90">
      <ol className="mb-2 list-decimal space-y-0.5 pl-4">
        <li>
          Abra{' '}
          <a
            href="https://sakuramangas.org/"
            target="_blank"
            rel="noreferrer"
            className="underline"
          >
            sakuramangas.org
          </a>{' '}
          <strong>neste mesmo navegador</strong> e passe o desafio.
        </li>
        <li>
          Aperte <kbd>F12</kbd> → aba <strong>Application</strong> (Aplicativo)
          → <strong>Cookies</strong> → <code>https://sakuramangas.org</code>.
        </li>
        <li>
          Copie o valor de <code>cf_clearance</code> e cole aqui embaixo.
        </li>
      </ol>
      <div className="flex flex-wrap gap-2">
        <input
          type="text"
          value={value}
          onChange={(e) => setValue(e.target.value)}
          placeholder="valor do cf_clearance"
          spellCheck={false}
          autoComplete="off"
          className="min-w-0 flex-1 rounded-md border border-amber-800 bg-neutral-950 px-2 py-1.5 font-mono text-xs text-neutral-100 placeholder:text-neutral-600 focus:border-amber-500 focus:outline-none"
        />
        <button
          type="button"
          onClick={save}
          disabled={busy || value.trim() === ''}
          className="inline-flex items-center gap-1.5 rounded-md bg-amber-500 px-3 py-1.5 font-semibold text-zinc-900 hover:bg-amber-400 disabled:opacity-50"
        >
          {busy && <Loader2 size={12} className="animate-spin" aria-hidden="true" />}
          Usar este cookie
        </button>
        {manual && (
          <button
            type="button"
            onClick={clear}
            disabled={busy}
            className="rounded-md border border-amber-800 px-3 py-1.5 text-amber-300 hover:bg-amber-900 disabled:opacity-50"
          >
            Remover cookie colado
          </button>
        )}
      </div>
      {error && <p className="mt-2 text-red-300">{error}</p>}
    </div>
  )
}
