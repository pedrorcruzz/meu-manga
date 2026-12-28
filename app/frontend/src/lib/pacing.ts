// Ritmo anti-bloqueio do backend (ver usecase/download.go). O Sakura bloqueia
// por "atividade incomum" quando recebe muitos capítulos seguidos, então o app
// baixa UM capítulo por vez, com intervalo, em lotes com pausa longa entre eles.
// O ritmo é ajustável na tela de Configurações (persistido no SQLite); aqui ele
// alimenta o aviso e a estimativa de tempo.

import { useEffect, useState } from "react";
import { api, type PacingDTO } from "~/api/client";

/** Padrão recomendado (espelha usecase.DefaultPacing). */
export const DEFAULT_PACING: PacingDTO = {
  chapterDelayMs: 8000,
  batchSize: 5,
  batchPauseMs: 90000,
};

/** Tempo médio para baixar um capítulo no navegador, em segundos. */
const CHAPTER_AVG_S = 30;
/** O backend soma até 50% de jitter: em média, +25%. */
const JITTER_AVG = 1.25;

let cached: PacingDTO | null = null;
const listeners = new Set<(p: PacingDTO) => void>();

/** Atualiza o ritmo em cache (após salvar nas Configurações). */
export function setCachedPacing(p: PacingDTO) {
  cached = p;
  for (const fn of listeners) fn(p);
}

/** Ritmo atual do backend (padrão até carregar). */
export function usePacing(): PacingDTO {
  const [p, setP] = useState<PacingDTO>(cached ?? DEFAULT_PACING);
  useEffect(() => {
    listeners.add(setP);
    if (!cached) {
      api
        .getPacing()
        .then((r) =>
          setCachedPacing({
            chapterDelayMs: r.chapterDelayMs,
            batchSize: r.batchSize,
            batchPauseMs: r.batchPauseMs,
          }),
        )
        .catch(() => {});
    }
    return () => {
      listeners.delete(setP);
    };
  }, []);
  return p;
}

/** Estimativa (em segundos) para baixar `n` capítulos seguindo o ritmo. */
export function estimateSeconds(n: number, p: PacingDTO): number {
  if (n <= 0) return 0;
  const gapS = (p.chapterDelayMs / 1000) * JITTER_AVG;
  const pauseS = (p.batchPauseMs / 1000) * JITTER_AVG;
  const batches = p.batchSize > 0 ? Math.floor((n - 1) / p.batchSize) : 0;
  const gaps = n - 1 - batches;
  return n * CHAPTER_AVG_S + gaps * gapS + batches * pauseS;
}

/** Formata uma duração aproximada: "~3 min", "~1 h 20 min". */
export function formatDuration(s: number): string {
  const min = Math.max(1, Math.round(s / 60));
  if (min < 60) return `~${String(min)} min`;
  const h = Math.floor(min / 60);
  const m = min % 60;
  return m ? `~${String(h)} h ${String(m)} min` : `~${String(h)} h`;
}

/** "8s", "1,5 min", "2 min". */
export function formatShort(ms: number): string {
  const s = ms / 1000;
  if (s < 60) return `${String(Math.round(s))}s`;
  const min = Math.round((s / 60) * 10) / 10;
  return `${String(min).replace(".", ",")} min`;
}

/** Texto curto do aviso para um download de `n` capítulos. */
export function pacingNotice(n: number, p: PacingDTO): string {
  const batch =
    p.batchSize > 0 && p.batchPauseMs > 0
      ? `, em lotes de ${String(p.batchSize)} com pausa de ~${formatShort(p.batchPauseMs)} entre eles`
      : "";
  return `Para o site não bloquear, baixamos 1 capítulo por vez (intervalo de ~${formatShort(p.chapterDelayMs)})${batch}. ${String(n)} capítulo${n === 1 ? "" : "s"} ≈ ${formatDuration(estimateSeconds(n, p))}.`;
}
