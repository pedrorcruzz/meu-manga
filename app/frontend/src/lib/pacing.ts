// Ritmo dos downloads (ver usecase/download.go): UM capítulo por vez, com
// intervalo e uma pausa maior a cada lote, para não sobrecarregar os sites.
// O ritmo é ajustável na tela de Configurações (persistido no SQLite); aqui ele
// alimenta o aviso e a estimativa de tempo.

import { useEffect, useState } from "react";
import { api, type PacingDTO } from "~/api/client";

/** Padrão recomendado (espelha usecase.DefaultPacing). */
export const DEFAULT_PACING: PacingDTO = {
  chapterDelayMs: 3000,
  batchSize: 10,
  batchPauseMs: 20000,
};

/** Tempo médio para baixar um capítulo, em segundos. */
const CHAPTER_AVG_S = 20;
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

/** Texto curto do aviso para um download. Com arquivos grandes, vale o tamanho:
 *  o tempo depende da velocidade do site. */
export function pacingNotice(
  chapters: { sizeMb?: number }[],
  p: PacingDTO,
): string {
  const n = chapters.length;
  const mb = chapters.reduce((sum, c) => sum + (c.sizeMb ?? 0), 0);
  const total = `${String(n)} capítulo${n === 1 ? "" : "s"}`;
  if (mb > 0) {
    const size =
      mb >= 1000 ? `${(mb / 1000).toFixed(1).replace(".", ",")} GB` : `${String(mb)} MB`;
    return `Arquivos grandes: ${total}, ${size}. Cada volume pode levar vários minutos; as páginas aparecem conforme baixam.`;
  }
  const batch =
    p.batchSize > 0 && p.batchPauseMs > 0
      ? ` e uma pausa de ~${formatShort(p.batchPauseMs)} a cada ${String(p.batchSize)}`
      : "";
  return `Baixamos 1 capítulo por vez, com intervalo de ~${formatShort(p.chapterDelayMs)}${batch}, para não sobrecarregar o site. ${total} ≈ ${formatDuration(estimateSeconds(n, p))}.`;
}
