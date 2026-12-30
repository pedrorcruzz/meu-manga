// Fim da aba Configurações: versão do app (com link para as Releases e aviso
// de versão nova) e "Desinstalar Meu Mangá", com popup de confirmação. Faz o
// mesmo que o "Desinstalar" da bandeja.

import { useEffect, useState } from "react";
import { createPortal } from "react-dom";
import {
  ArrowUpCircle,
  ExternalLink,
  Info,
  Loader2,
  Trash2,
} from "lucide-react";
import { api } from "~/api/client";
import {
  RELEASES_URL,
  useUpdateInfo,
  versionLabel,
} from "~/hooks/useUpdateInfo";
import { ClosedScreen, tryCloseTab } from "./ClosedScreen";

type State = "idle" | "confirming" | "working" | "done";

export function AboutSection() {
  const info = useUpdateInfo();
  const [state, setState] = useState<State>("idle");

  // Esc fecha o popup
  useEffect(() => {
    if (state !== "confirming") return;
    const onKey = (e: KeyboardEvent) => e.key === "Escape" && setState("idle");
    window.addEventListener("keydown", onKey);
    return () => window.removeEventListener("keydown", onKey);
  }, [state]);

  async function handleConfirm() {
    setState("working");
    await api.uninstall();
    tryCloseTab();
    setState("done");
  }

  if (state === "done") return <ClosedScreen reason="uninstall" />;

  return (
    <>
      {/* Sobre: versão + Releases */}
      <section className="space-y-3 rounded-xl border border-neutral-800 bg-neutral-900/50 p-4">
        <div className="flex items-start gap-2.5">
          <Info
            size={16}
            className="mt-0.5 shrink-0 text-neutral-400"
            aria-hidden="true"
          />
          <div className="min-w-0 flex-1">
            <h2 className="text-sm font-semibold text-neutral-100">
              Meu Mangá {versionLabel(info?.current)}
            </h2>
            <p className="mt-0.5 text-xs text-neutral-500">
              {info?.available
                ? `Saiu a versão ${info.latest}. Baixe e instale por cima: seu histórico e suas configurações continuam.`
                : "Veja as versões publicadas e o que mudou em cada uma."}
            </p>
          </div>
        </div>
        <div className="flex flex-wrap gap-2">
          {info?.available && (
            <a
              href={info.url}
              target="_blank"
              rel="noreferrer"
              className="flex items-center gap-1.5 rounded-lg bg-emerald-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-emerald-500"
            >
              <ArrowUpCircle size={14} aria-hidden="true" />
              Baixar a v{info.latest}
            </a>
          )}
          <a
            href={RELEASES_URL}
            target="_blank"
            rel="noreferrer"
            className="flex items-center gap-1.5 rounded-lg border border-neutral-700 px-4 py-2 text-sm text-neutral-200 transition-colors hover:bg-neutral-800"
          >
            <ExternalLink size={14} aria-hidden="true" />
            Ver versões (Releases)
          </a>
        </div>
      </section>

      {/* Zona de perigo: desinstalar */}
      <section className="space-y-3 rounded-xl border border-red-900/50 bg-red-950/10 p-4">
        <div className="flex items-start gap-2.5">
          <Trash2
            size={16}
            className="mt-0.5 shrink-0 text-red-400"
            aria-hidden="true"
          />
          <div className="min-w-0 flex-1">
            <h2 className="text-sm font-semibold text-neutral-100">
              Desinstalar o Meu Mangá
            </h2>
            <p className="mt-0.5 text-xs text-neutral-500">
              Encerra o app e apaga do computador o programa, o histórico, as
              configurações e a sessão salva. Os mangás que você baixou não são
              apagados.
            </p>
          </div>
        </div>
        <button
          type="button"
          onClick={() => setState("confirming")}
          className="flex items-center gap-1.5 rounded-lg border border-red-900/60 bg-neutral-900/60 px-4 py-2 text-sm font-medium text-red-300 transition hover:border-red-800 hover:bg-red-950/40"
        >
          <Trash2 size={14} aria-hidden="true" />
          Desinstalar Meu Mangá
        </button>
      </section>

      {(state === "confirming" || state === "working") &&
        createPortal(
          <div
            className="fixed inset-0 z-[90] flex h-screen w-screen items-center justify-center bg-black/80 px-4 backdrop-blur-md"
            onClick={() => state === "confirming" && setState("idle")}
            role="dialog"
            aria-modal="true"
          >
            <div
              className="w-full max-w-sm rounded-2xl border border-neutral-800 bg-neutral-900 p-6 text-center shadow-2xl"
              onClick={(e) => e.stopPropagation()}
            >
              <div className="mx-auto mb-4 flex h-12 w-12 items-center justify-center rounded-full border border-red-900/50 bg-red-950/40">
                <Trash2 size={22} className="text-red-400" aria-hidden="true" />
              </div>
              <h2 className="text-lg font-semibold text-neutral-100">
                Desinstalar o Meu Mangá?
              </h2>
              <p className="mt-2 text-sm text-neutral-400">
                O app é encerrado e apagado deste computador, junto com o
                histórico, as configurações e a sessão salva.
              </p>
              <p className="mt-2 text-sm font-medium text-neutral-300">
                Os mangás que você baixou não são apagados.
              </p>
              <div className="mt-6 flex justify-center gap-3">
                <button
                  type="button"
                  onClick={() => setState("idle")}
                  disabled={state === "working"}
                  className="rounded-lg border border-neutral-700 bg-neutral-800 px-4 py-2 text-sm font-medium text-neutral-200 transition hover:bg-neutral-700 disabled:opacity-50"
                >
                  Cancelar
                </button>
                <button
                  type="button"
                  onClick={() => void handleConfirm()}
                  disabled={state === "working"}
                  className="inline-flex items-center gap-1.5 rounded-lg bg-red-600 px-4 py-2 text-sm font-semibold text-white transition hover:bg-red-500 disabled:opacity-60"
                >
                  {state === "working" ? (
                    <Loader2
                      size={14}
                      className="animate-spin"
                      aria-hidden="true"
                    />
                  ) : (
                    <Trash2 size={14} aria-hidden="true" />
                  )}
                  Desinstalar
                </button>
              </div>
            </div>
          </div>,
          document.body,
        )}
    </>
  );
}
