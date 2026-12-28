// Banner app-wide que aparece quando a verificação do Cloudflare está pendente.
// Renderizado acima do <main> em __root.tsx via SessionProvider.
//
// Caminho principal: "Passar a verificação" abre uma janela do navegador só
// para o desafio; o app lê o cookie direto dessa janela. Funciona com qualquer
// navegador, inclusive Edge/Chrome no Windows (cujo arquivo de cookies o app
// não consegue ler). "Abrir no meu navegador" e "Colar cookie" ficam como
// alternativas.

import { useEffect, useState, type ReactNode } from "react";
import {
  AlertCircle,
  ArrowUpRight,
  Check,
  ChevronDown,
  Info,
  Loader2,
  RotateCw,
  ShieldCheck,
  ShieldAlert,
} from "lucide-react";
import { api } from "~/api/client";
import { useSessionContext } from "~/context/session";

const SITE = "https://sakuramangas.org/";

type Phase = "idle" | "window" | "finishing" | "browser" | "checking";

export function CloudflareBanner() {
  const { session, valid, justBecameValid, loading, refresh } =
    useSessionContext();
  const reason = session?.reason;
  // Edge/Chrome no Windows (cookie protegido) ou navegador travando o arquivo:
  // ler do navegador não vai dar; a janela do app é o caminho.
  const browserBlocked = reason === "app_bound" || reason === "locked";
  const showDetail = !!reason && reason !== "no_cookie" && reason !== "ok";

  const [moreOpen, setMoreOpen] = useState(false);
  useEffect(() => {
    if (reason === "manual_bad") setMoreOpen(true);
  }, [reason]);

  // Janela de verificação do app
  const [solving, setSolving] = useState(false);
  const [finishing, setFinishing] = useState(false);
  const [error, setError] = useState<string | null>(null);

  // "Abrir no meu navegador": reverifica a cada 4 s até a sessão valer.
  const [awaiting, setAwaiting] = useState(false);
  useEffect(() => {
    if (!awaiting) return;
    const id = setInterval(refresh, 4000);
    return () => clearInterval(id);
  }, [awaiting, refresh]);
  useEffect(() => {
    if (valid === true) setAwaiting(false);
  }, [valid]);

  async function solveInWindow() {
    setSolving(true);
    setFinishing(false);
    setAwaiting(false);
    setError(null);
    try {
      await api.solveSession();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setSolving(false);
      setFinishing(false);
      refresh();
    }
  }

  async function finishSolve() {
    setFinishing(true);
    await api.solveSessionDone().catch(() => {});
  }

  if (justBecameValid) {
    return (
      <Shell tone="ok">
        <IconTile tone="ok">
          <Check size={18} aria-hidden="true" />
        </IconTile>
        <div className="min-w-0 flex-1">
          <p className="text-sm font-semibold text-emerald-100">
            Verificação concluída
          </p>
          <p className="text-xs text-emerald-200/70">
            Tudo certo: pode buscar e baixar. Os downloads continuam sozinhos.
          </p>
        </div>
      </Shell>
    );
  }

  if (valid !== false) return null;

  const phase: Phase = finishing
    ? "finishing"
    : solving
      ? "window"
      : awaiting
        ? "browser"
        : loading
          ? "checking"
          : "idle";

  const copy: Record<Phase, { title: string; text: ReactNode }> = {
    idle: {
      title: "Falta passar a verificação do site",
      text: (
        <>
          O Sakura Mangás usa o Cloudflare para barrar robôs. Passe o desafio
          uma vez e o app volta a buscar e baixar, de onde parou.
        </>
      ),
    },
    window: {
      title: "Janela de verificação aberta",
      text: null,
    },
    finishing: {
      title: "Conferindo a verificação…",
      text: "Lendo o resultado na janela e testando com o site.",
    },
    browser: {
      title: "Esperando você passar no navegador…",
      text: (
        <>
          Passe o desafio na aba que abriu. O app percebe sozinho em alguns
          segundos{browserBlocked ? "" : ", não precisa clicar em nada"}.
        </>
      ),
    },
    checking: {
      title: "Conferindo sua sessão…",
      text: "Só um instante.",
    },
  };

  const busy = phase === "window" || phase === "finishing";

  return (
    <Shell tone="warn">
      <IconTile tone="warn">
        {phase === "idle" ? (
          <ShieldAlert size={18} aria-hidden="true" />
        ) : (
          <Loader2 size={18} className="animate-spin" aria-hidden="true" />
        )}
      </IconTile>

      <div className="min-w-0 flex-1 space-y-3">
        <div className="space-y-1">
          <p className="text-sm font-semibold text-amber-50">
            {copy[phase].title}
          </p>
          {phase === "window" ? (
            <ol className="grid gap-1.5 pt-1 text-xs text-amber-100/80 sm:grid-cols-3">
              <Step n={1}>Passe o desafio na janela que abriu</Step>
              <Step n={2}>Espere o Sakura Mangás carregar</Step>
              <Step n={3}>
                Clique em <strong className="text-amber-50">Pronto</strong> ou
                feche a janela
              </Step>
            </ol>
          ) : (
            <p className="text-xs leading-relaxed text-amber-100/70">
              {copy[phase].text}
            </p>
          )}
        </div>

        {/* No Windows com Edge/Chrome, ler do navegador não funciona */}
        {browserBlocked && phase !== "window" && phase !== "finishing" && (
          <p className="flex items-start gap-2 rounded-xl bg-amber-500/10 px-3 py-2 text-xs leading-relaxed text-amber-100/90 ring-1 ring-amber-400/20">
            <Info size={14} className="mt-0.5 shrink-0" aria-hidden="true" />
            <span>
              {session?.browser ? `O ${session.browser}` : "Seu navegador"} não
              deixa outros programas lerem a verificação. Use{" "}
              <strong className="text-amber-50">Passar a verificação</strong>:
              ela abre uma janela própria e funciona sempre.
            </span>
          </p>
        )}

        {error && (
          <p className="flex items-start gap-2 rounded-xl bg-red-500/10 px-3 py-2 text-xs leading-relaxed text-red-200 ring-1 ring-red-400/25">
            <AlertCircle
              size={14}
              className="mt-0.5 shrink-0"
              aria-hidden="true"
            />
            <span>{error}</span>
          </p>
        )}

        <div className="flex flex-wrap items-center gap-2">
          {busy ? (
            <PrimaryButton
              onClick={() => void finishSolve()}
              disabled={phase === "finishing"}
            >
              {phase === "finishing" ? (
                <Loader2
                  size={15}
                  className="animate-spin"
                  aria-hidden="true"
                />
              ) : (
                <Check size={15} aria-hidden="true" />
              )}
              {phase === "finishing" ? "Conferindo…" : "Pronto, já passei"}
            </PrimaryButton>
          ) : (
            <>
              <PrimaryButton onClick={() => void solveInWindow()}>
                <ShieldCheck size={15} aria-hidden="true" />
                Passar a verificação
              </PrimaryButton>
              <a
                href={SITE}
                target="_blank"
                rel="noreferrer"
                onClick={() => setAwaiting(true)}
                className="inline-flex items-center gap-1.5 rounded-full px-4 py-2 text-sm font-medium text-amber-100 ring-1 ring-amber-400/30 transition hover:bg-amber-400/10"
              >
                Abrir no meu navegador
                <ArrowUpRight size={14} aria-hidden="true" />
              </a>
              <button
                type="button"
                onClick={refresh}
                disabled={loading}
                className="inline-flex items-center gap-1.5 rounded-full px-3 py-2 text-sm text-amber-200/80 transition hover:bg-amber-400/10 hover:text-amber-100 disabled:opacity-50"
              >
                <RotateCw
                  size={14}
                  className={loading ? "animate-spin" : ""}
                  aria-hidden="true"
                />
                Verificar de novo
              </button>
              <button
                type="button"
                onClick={() => setMoreOpen((o) => !o)}
                aria-expanded={moreOpen}
                className="ml-auto inline-flex items-center gap-1 rounded-full px-3 py-2 text-xs text-amber-200/60 transition hover:text-amber-100"
              >
                Colar cookie
                <ChevronDown
                  size={13}
                  aria-hidden="true"
                  className={moreOpen ? "rotate-180 transition" : "transition"}
                />
              </button>
            </>
          )}
        </div>

        {showDetail && session && !busy && !browserBlocked && (
          <p className="flex items-start gap-1.5 text-[11px] leading-relaxed text-amber-200/55">
            <Info size={12} className="mt-0.5 shrink-0" aria-hidden="true" />
            {session.detail}
          </p>
        )}

        {moreOpen && !busy && (
          <ManualCookie manual={!!session?.manual} onDone={refresh} />
        )}
      </div>
    </Shell>
  );
}

type Tone = "warn" | "ok";

/** Cartão arredondado e flutuante no topo da página. */
function Shell({ tone, children }: { tone: Tone; children: ReactNode }) {
  const look =
    tone === "ok"
      ? "from-emerald-500/15 via-neutral-900/90 to-neutral-900/90 ring-emerald-400/25"
      : "from-amber-500/15 via-neutral-900/90 to-neutral-900/90 ring-amber-400/25";
  return (
    <div className="px-4 pb-1 pt-4" role="status" aria-live="polite">
      <div
        className={`mx-auto flex max-w-5xl items-start gap-3.5 rounded-2xl bg-gradient-to-br p-4 shadow-xl shadow-black/30 ring-1 backdrop-blur ${look}`}
      >
        {children}
      </div>
    </div>
  );
}

function IconTile({ tone, children }: { tone: Tone; children: ReactNode }) {
  const look =
    tone === "ok"
      ? "bg-emerald-400/15 text-emerald-300 ring-emerald-400/30"
      : "bg-amber-400/15 text-amber-300 ring-amber-400/30";
  return (
    <div
      className={`flex h-10 w-10 shrink-0 items-center justify-center rounded-xl ring-1 ${look}`}
    >
      {children}
    </div>
  );
}

function PrimaryButton({
  onClick,
  disabled,
  children,
}: {
  onClick: () => void;
  disabled?: boolean;
  children: ReactNode;
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className="inline-flex items-center gap-1.5 rounded-full bg-amber-400 px-4 py-2 text-sm font-semibold text-zinc-900 shadow-md shadow-amber-500/20 transition hover:bg-amber-300 active:scale-[0.98] disabled:opacity-60"
    >
      {children}
    </button>
  );
}

function Step({ n, children }: { n: number; children: ReactNode }) {
  return (
    <li className="flex items-center gap-2 rounded-xl bg-white/[0.04] px-2.5 py-2 ring-1 ring-white/5">
      <span className="flex h-5 w-5 shrink-0 items-center justify-center rounded-full bg-amber-400/20 font-mono text-[10px] font-semibold text-amber-200">
        {n}
      </span>
      <span>{children}</span>
    </li>
  );
}

/**
 * Último recurso: copiar o cf_clearance no DevTools e colar aqui. O UA vai
 * junto (o cookie só vale com o UA de quem resolveu).
 */
function ManualCookie({
  manual,
  onDone,
}: {
  manual: boolean;
  onDone: () => void;
}) {
  const [value, setValue] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  async function save() {
    setBusy(true);
    setError(null);
    try {
      await api.setManualSession(value, navigator.userAgent);
      setValue("");
      onDone();
    } catch (e) {
      setError(e instanceof Error ? e.message : String(e));
    } finally {
      setBusy(false);
    }
  }

  async function clear() {
    setBusy(true);
    try {
      await api.clearManualSession();
      onDone();
    } finally {
      setBusy(false);
    }
  }

  return (
    <div className="space-y-3 rounded-xl bg-black/20 p-3.5 text-xs text-amber-100/80 ring-1 ring-white/5">
      <ol className="space-y-1.5">
        <li className="flex gap-2">
          <span className="font-mono text-amber-300/70">1.</span>
          <span>
            Abra{" "}
            <a
              href={SITE}
              target="_blank"
              rel="noreferrer"
              className="underline decoration-amber-300/40 underline-offset-2 hover:text-amber-50"
            >
              sakuramangas.org
            </a>{" "}
            <strong className="text-amber-50">neste mesmo navegador</strong> e
            passe o desafio.
          </span>
        </li>
        <li className="flex gap-2">
          <span className="font-mono text-amber-300/70">2.</span>
          <span>
            Aperte <kbd className="rounded bg-white/10 px-1">F12</kbd> → aba{" "}
            <strong className="text-amber-50">Application</strong> (Aplicativo)
            → <strong className="text-amber-50">Cookies</strong> →{" "}
            <code>https://sakuramangas.org</code>.
          </span>
        </li>
        <li className="flex gap-2">
          <span className="font-mono text-amber-300/70">3.</span>
          <span>
            Copie o valor de <code>cf_clearance</code> e cole aqui embaixo.
          </span>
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
          className="min-w-0 flex-1 rounded-full bg-neutral-950/80 px-4 py-2 font-mono text-xs text-neutral-100 ring-1 ring-white/10 placeholder:text-neutral-600 focus:outline-none focus:ring-amber-400/50"
        />
        <button
          type="button"
          onClick={() => void save()}
          disabled={busy || value.trim() === ""}
          className="inline-flex items-center gap-1.5 rounded-full bg-amber-400 px-4 py-2 font-semibold text-zinc-900 transition hover:bg-amber-300 disabled:opacity-50"
        >
          {busy && (
            <Loader2 size={12} className="animate-spin" aria-hidden="true" />
          )}
          Usar este cookie
        </button>
        {manual && (
          <button
            type="button"
            onClick={() => void clear()}
            disabled={busy}
            className="rounded-full px-4 py-2 text-amber-200 ring-1 ring-amber-400/30 transition hover:bg-amber-400/10 disabled:opacity-50"
          >
            Remover cookie colado
          </button>
        )}
      </div>
      {error && <p className="text-red-300">{error}</p>}
    </div>
  );
}
