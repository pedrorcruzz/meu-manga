// Configurações — conectores (fontes ligadas/desligadas), o ritmo
// anti-bloqueio dos downloads e, no fim, a versão e o "Desinstalar". O Sakura
// bloqueia por "atividade incomum" quando recebe muitos capítulos seguidos; o
// app baixa 1 capítulo por vez, com intervalo, em lotes com pausa longa. Os
// valores ficam no SQLite (sobrevivem a fechar o app) e valem a partir do
// próximo capítulo, sem reiniciar.

import { createFileRoute, Link } from "@tanstack/react-router";
import { useEffect, useMemo, useState } from "react";
import {
  AlertTriangle,
  ArrowLeft,
  CheckCircle2,
  Loader2,
  Plug,
  Search,
  X,
  RotateCcw,
  Save,
  Settings as SettingsIcon,
  ShieldCheck,
  Turtle,
} from "lucide-react";
import { api, type Connector, type PacingDTO } from "~/api/client";
import { AboutSection } from "~/components/AboutSection";
import { HelpButton } from "~/components/HelpButton";
import {
  DEFAULT_PACING,
  estimateSeconds,
  formatDuration,
  setCachedPacing,
} from "~/lib/pacing";

export const Route = createFileRoute("/configuracoes")({
  component: ConfiguracoesPage,
});

function errMsg(e: unknown): string {
  return e instanceof Error ? e.message : String(e);
}

/** Formulário em segundos (mais amigável que ms). */
interface Form {
  delayS: string;
  batchSize: string;
  pauseS: string;
}

const toForm = (p: PacingDTO): Form => ({
  delayS: String(p.chapterDelayMs / 1000),
  batchSize: String(p.batchSize),
  pauseS: String(p.batchPauseMs / 1000),
});

function fromForm(f: Form): PacingDTO | null {
  const d = Number(f.delayS.replace(",", "."));
  const b = Number(f.batchSize);
  const p = Number(f.pauseS.replace(",", "."));
  if (![d, b, p].every((n) => Number.isFinite(n) && n >= 0)) return null;
  if (!Number.isInteger(b)) return null;
  return {
    chapterDelayMs: Math.round(d * 1000),
    batchSize: b,
    batchPauseMs: Math.round(p * 1000),
  };
}

const same = (a: PacingDTO, b: PacingDTO) =>
  a.chapterDelayMs === b.chapterDelayMs &&
  a.batchSize === b.batchSize &&
  a.batchPauseMs === b.batchPauseMs;

function ConfiguracoesPage() {
  const [recommended, setRecommended] = useState<PacingDTO>(DEFAULT_PACING);
  const [saved, setSaved] = useState<PacingDTO | null>(null);
  const [form, setForm] = useState<Form>(toForm(DEFAULT_PACING));
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);
  const [ok, setOk] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    api
      .getPacing()
      .then((r) => {
        if (!alive) return;
        setRecommended(r.recommended);
        setSaved(r);
        setForm(toForm(r));
      })
      .catch((e) => alive && setError(errMsg(e)));
    return () => {
      alive = false;
    };
  }, []);

  const parsed = fromForm(form);
  const dirty = parsed != null && saved != null && !same(parsed, saved);
  const isDefault = saved != null && same(saved, recommended);
  // Mais agressivo que o recomendado = mais risco de bloqueio.
  const risky =
    parsed != null &&
    (parsed.chapterDelayMs < recommended.chapterDelayMs ||
      parsed.batchSize === 0 ||
      parsed.batchSize > recommended.batchSize ||
      parsed.batchPauseMs < recommended.batchPauseMs);

  async function save(p: PacingDTO, msg: string) {
    setBusy(true);
    setError(null);
    setOk(null);
    try {
      const r = await api.updatePacing(p);
      setSaved(r);
      setForm(toForm(r));
      setCachedPacing(r);
      setOk(msg);
    } catch (e) {
      setError(errMsg(e));
    } finally {
      setBusy(false);
    }
  }

  const field = (
    key: keyof Form,
    label: string,
    unit: string,
    hint: string,
    rec: string,
  ) => (
    <label className="flex flex-col gap-1.5 rounded-lg border border-neutral-800 bg-neutral-950/40 p-3">
      <span className="text-xs font-semibold text-neutral-200">{label}</span>
      <div className="flex items-center gap-2">
        <input
          type="number"
          min={0}
          step={key === "batchSize" ? 1 : 0.5}
          inputMode="decimal"
          value={form[key]}
          onChange={(e) => {
            setOk(null);
            setForm((f) => ({ ...f, [key]: e.target.value }));
          }}
          className="w-24 rounded-lg border border-neutral-800 bg-neutral-900/60 px-2.5 py-1.5 font-mono text-sm text-neutral-100 focus:border-neutral-600 focus:outline-none"
        />
        <span className="font-mono text-xs text-neutral-500">{unit}</span>
        <span className="ml-auto font-mono text-[10px] text-emerald-400/70">
          recomendado: {rec}
        </span>
      </div>
      <span className="text-[11px] leading-snug text-neutral-500">{hint}</span>
    </label>
  );

  return (
    <div className="space-y-6">
      <Link
        to="/"
        className="flex w-fit items-center gap-1.5 text-sm text-neutral-500 transition-colors hover:text-neutral-200"
      >
        <ArrowLeft size={15} aria-hidden="true" />
        Voltar
      </Link>

      {/* Cabeçalho */}
      <div className="flex items-center gap-2.5">
        <SettingsIcon
          size={20}
          className="text-violet-400/80"
          aria-hidden="true"
        />
        <div>
          <h1 className="text-xl font-semibold text-neutral-100">
            Configurações
          </h1>
          <p className="text-xs text-neutral-500">
            Preferências do app — ficam salvas mesmo ao fechar.
          </p>
        </div>
      </div>

      <ConnectorsSection />

      {/* Ritmo dos downloads */}
      <section className="space-y-4 rounded-xl border border-neutral-800 bg-neutral-900/50 p-4">
        <div className="flex items-start gap-2.5">
          <Turtle
            size={16}
            className="mt-0.5 shrink-0 text-sky-400"
            aria-hidden="true"
          />
          <div className="min-w-0 flex-1">
            <h2 className="flex items-center gap-2 text-sm font-semibold text-neutral-100">
              Ritmo dos downloads
              {isDefault && (
                <span className="flex items-center gap-1 rounded border border-emerald-800/50 bg-emerald-950/40 px-1.5 py-0.5 font-mono text-[10px] font-normal text-emerald-300">
                  <ShieldCheck size={9} aria-hidden="true" />
                  padrão recomendado
                </span>
              )}
            </h2>
            <p className="text-xs leading-relaxed text-neutral-500">
              O site bloqueia por “atividade incomum” quando recebe muitos
              capítulos seguidos. O app baixa{" "}
              <span className="font-semibold text-neutral-300">
                1 capítulo por vez
              </span>
              , com intervalo, e faz uma pausa longa a cada lote. Vale para
              qualquer download, até vários clicados à mão.
            </p>
          </div>
          <HelpButton label="Como funciona o ritmo?" align="right">
            Depois de cada capítulo, o app espera o intervalo (+ até 50%
            aleatório, para não parecer robô). A cada lote completo, espera a
            pausa entre lotes. Se o site bloquear mesmo assim, o download espera
            a liberação, continua sozinho e passa a ir mais devagar. As mudanças
            valem a partir do próximo capítulo, sem reiniciar.
          </HelpButton>
        </div>

        <div className="grid gap-3 sm:grid-cols-3">
          {field(
            "delayS",
            "Intervalo entre capítulos",
            "seg",
            "Espera depois de cada capítulo.",
            `${String(recommended.chapterDelayMs / 1000)}s`,
          )}
          {field(
            "batchSize",
            "Capítulos por lote",
            "cap.",
            "Quantos seguidos antes da pausa longa. 0 = sem lotes.",
            String(recommended.batchSize),
          )}
          {field(
            "pauseS",
            "Pausa entre lotes",
            "seg",
            "Descanso longo depois de cada lote.",
            `${String(recommended.batchPauseMs / 1000)}s`,
          )}
        </div>

        {/* Estimativa com os valores do formulário */}
        {parsed && (
          <p className="font-mono text-[11px] text-neutral-500">
            Estimativa: 10 cap. {formatDuration(estimateSeconds(10, parsed))} ·
            50 cap. {formatDuration(estimateSeconds(50, parsed))} · 200 cap.{" "}
            {formatDuration(estimateSeconds(200, parsed))}
          </p>
        )}

        {risky && (
          <p className="flex items-start gap-1.5 rounded-lg border border-amber-800/40 bg-amber-950/20 px-2.5 py-1.5 text-[11px] leading-snug text-amber-200/80">
            <AlertTriangle
              size={12}
              className="mt-0.5 shrink-0"
              aria-hidden="true"
            />
            Mais rápido que o recomendado: aumenta a chance de o site bloquear
            por “atividade incomum” (aí o download para até a liberação).
          </p>
        )}
        {parsed == null && (
          <p className="text-[11px] text-red-400">
            Use números positivos (capítulos por lote: inteiro).
          </p>
        )}
        {error && (
          <div className="rounded-lg border border-red-900/40 bg-red-950/30 px-3 py-2 font-mono text-xs text-red-400">
            {error}
          </div>
        )}
        {ok && !dirty && (
          <p className="flex items-center gap-1.5 font-mono text-xs text-emerald-400">
            <CheckCircle2 size={12} aria-hidden="true" />
            {ok}
          </p>
        )}

        <div className="flex flex-wrap items-center gap-2">
          <button
            type="button"
            onClick={() => parsed && void save(parsed, "Salvo.")}
            disabled={!dirty || busy}
            className="flex items-center gap-1.5 rounded-lg bg-violet-600 px-4 py-2 text-sm font-semibold text-white transition-colors hover:bg-violet-500 disabled:cursor-not-allowed disabled:opacity-50"
          >
            {busy ? (
              <Loader2 size={14} className="animate-spin" aria-hidden="true" />
            ) : (
              <Save size={14} aria-hidden="true" />
            )}
            Salvar
          </button>
          <button
            type="button"
            onClick={() =>
              void save(recommended, "Padrão recomendado restaurado.")
            }
            disabled={busy || (isDefault && !dirty)}
            className="flex items-center gap-1.5 rounded-lg border border-neutral-700 px-4 py-2 text-sm transition-colors hover:bg-neutral-800 disabled:cursor-not-allowed disabled:opacity-50"
          >
            <RotateCcw size={14} aria-hidden="true" />
            Restaurar padrão
          </button>
        </div>
      </section>

      <AboutSection />
    </div>
  );
}

/** Toggle acessível (role=switch) no estilo do site. */
function Toggle({
  on,
  disabled,
  label,
  onChange,
}: {
  on: boolean;
  disabled?: boolean;
  label: string;
  onChange: (on: boolean) => void;
}) {
  return (
    <button
      type="button"
      role="switch"
      aria-checked={on}
      aria-label={label}
      disabled={disabled}
      onClick={() => onChange(!on)}
      className={`relative inline-flex h-5 w-9 shrink-0 items-center rounded-full border transition-colors disabled:cursor-not-allowed disabled:opacity-50 ${
        on
          ? "border-violet-500 bg-violet-600"
          : "border-neutral-700 bg-neutral-800"
      }`}
    >
      <span
        className={`inline-block h-3.5 w-3.5 rounded-full bg-white shadow transition-transform ${
          on ? "translate-x-[18px]" : "translate-x-[2px]"
        }`}
      />
    </button>
  );
}

/**
 * Conectores (fontes/sites). Desativado = some da busca e não aceita downloads
 * novos. Salvo no SQLite: continua desativado depois de fechar o app.
 */
function ConnectorsSection() {
  const [list, setList] = useState<Connector[] | null>(null);
  const [query, setQuery] = useState("");
  const [busy, setBusy] = useState(false);
  const [error, setError] = useState<string | null>(null);

  useEffect(() => {
    let alive = true;
    api
      .connectors()
      .then((l) => alive && setList(l))
      .catch((e) => alive && setError(errMsg(e)));
    return () => {
      alive = false;
    };
  }, []);

  async function run(fn: () => Promise<Connector[]>) {
    setBusy(true);
    setError(null);
    try {
      setList(await fn());
    } catch (e) {
      setError(errMsg(e));
    } finally {
      setBusy(false);
    }
  }

  const filtered = useMemo(() => {
    const q = query.trim().toLowerCase();
    if (!list) return [];
    if (!q) return list;
    return list.filter(
      (c) => c.name.toLowerCase().includes(q) || c.id.toLowerCase().includes(q),
    );
  }, [list, query]);

  const total = list?.length ?? 0;
  const active = list?.filter((c) => c.enabled).length ?? 0;

  return (
    <section className="space-y-4 rounded-xl border border-neutral-800 bg-neutral-900/50 p-4">
      <div className="flex items-start gap-2.5">
        <Plug
          size={16}
          className="mt-0.5 shrink-0 text-sky-400"
          aria-hidden="true"
        />
        <div className="min-w-0 flex-1">
          <h2 className="flex items-center gap-2 text-sm font-semibold text-neutral-100">
            Conectores
            <span className="font-mono text-[10px] font-normal text-neutral-500">
              {active}/{total} ativos
            </span>
          </h2>
          <p className="text-xs leading-relaxed text-neutral-500">
            Os sites de onde o app busca e baixa. Desativado, o conector some da
            busca e não aceita downloads novos.
          </p>
        </div>
      </div>

      <div className="flex flex-wrap items-center gap-2">
        <div className="relative min-w-[12rem] flex-1">
          <Search
            size={14}
            className="pointer-events-none absolute left-3 top-1/2 -translate-y-1/2 text-neutral-600"
            aria-hidden="true"
          />
          <input
            type="text"
            value={query}
            onChange={(e) => setQuery(e.target.value)}
            placeholder="Buscar conector…"
            aria-label="Buscar conector"
            className="w-full rounded-lg border border-neutral-800 bg-neutral-900/60 py-2 pl-9 pr-9 text-sm placeholder:text-neutral-600 focus:border-neutral-600 focus:outline-none"
          />
          {query && (
            <button
              type="button"
              onClick={() => setQuery("")}
              aria-label="Limpar busca"
              className="absolute right-2.5 top-1/2 -translate-y-1/2 rounded p-0.5 text-neutral-600 transition-colors hover:text-neutral-300"
            >
              <X size={14} />
            </button>
          )}
        </div>
        <button
          type="button"
          onClick={() => void run(() => api.setAllConnectors(true))}
          disabled={busy || total === 0 || active === total}
          className="rounded-lg border border-neutral-700 px-3 py-2 text-xs transition-colors hover:bg-neutral-800 disabled:cursor-not-allowed disabled:opacity-50"
        >
          Ativar todos
        </button>
        <button
          type="button"
          onClick={() => void run(() => api.setAllConnectors(false))}
          disabled={busy || active === 0}
          className="rounded-lg border border-neutral-700 px-3 py-2 text-xs transition-colors hover:bg-neutral-800 disabled:cursor-not-allowed disabled:opacity-50"
        >
          Desativar todos
        </button>
      </div>

      {error && (
        <div className="rounded-lg border border-red-900/40 bg-red-950/30 px-3 py-2 font-mono text-xs text-red-400">
          {error}
        </div>
      )}

      {list == null && !error ? (
        <p className="flex items-center gap-1.5 font-mono text-xs text-neutral-500">
          <Loader2 size={12} className="animate-spin" aria-hidden="true" />
          carregando…
        </p>
      ) : filtered.length === 0 ? (
        <p className="py-4 text-center font-mono text-xs text-neutral-600">
          Nenhum conector encontrado.
        </p>
      ) : (
        <ul className="divide-y divide-neutral-800/70 overflow-hidden rounded-lg border border-neutral-800">
          {filtered.map((c) => (
            <li
              key={c.id}
              className="flex items-center gap-3 bg-neutral-950/40 px-3 py-2.5"
            >
              <div className="min-w-0 flex-1">
                <p
                  className={`truncate text-sm ${c.enabled ? "text-neutral-100" : "text-neutral-500"}`}
                >
                  {c.name}
                </p>
                <p className="font-mono text-[10px] text-neutral-600">{c.id}</p>
              </div>
              <span
                className={`font-mono text-[10px] ${c.enabled ? "text-emerald-400/80" : "text-neutral-600"}`}
              >
                {c.enabled ? "ativo" : "desativado"}
              </span>
              <Toggle
                on={c.enabled}
                disabled={busy}
                label={`${c.enabled ? "Desativar" : "Ativar"} ${c.name}`}
                onChange={(on) => void run(() => api.setConnector(c.id, on))}
              />
            </li>
          ))}
        </ul>
      )}
      {total > 0 && active === 0 && (
        <p className="flex items-start gap-1.5 text-[11px] leading-snug text-amber-200/80">
          <AlertTriangle
            size={12}
            className="mt-0.5 shrink-0"
            aria-hidden="true"
          />
          Com todos desativados, a busca não encontra nada.
        </p>
      )}
    </section>
  );
}
