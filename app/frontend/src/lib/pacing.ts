// Ritmo anti-bloqueio do backend (ver usecase/download.go). O Sakura bloqueia
// por "atividade incomum" quando recebe muitos capítulos seguidos, então o app
// baixa UM capítulo por vez, com intervalo, em lotes com pausa longa entre eles.
// Valores padrão do backend (MM_CHAPTER_DELAY_MS, MM_BATCH_SIZE,
// MM_BATCH_PAUSE_MS); aqui servem só para o aviso e a estimativa de tempo.

/** Capítulos por lote antes da pausa longa. */
export const BATCH_SIZE = 5;
/** Intervalo médio entre capítulos, em segundos (8s + jitter). */
export const CHAPTER_GAP_S = 10;
/** Pausa média entre lotes, em segundos (90s + jitter). */
export const BATCH_PAUSE_S = 112;
/** Tempo médio para baixar um capítulo no navegador, em segundos. */
const CHAPTER_AVG_S = 30;

/** Estimativa (em segundos) para baixar `n` capítulos seguindo o ritmo. */
export function estimateSeconds(n: number): number {
  if (n <= 0) return 0;
  const batches = Math.floor((n - 1) / BATCH_SIZE);
  const gaps = n - 1 - batches;
  return n * CHAPTER_AVG_S + gaps * CHAPTER_GAP_S + batches * BATCH_PAUSE_S;
}

/** Formata uma duração aproximada: "~3 min", "~1 h 20 min". */
export function formatDuration(s: number): string {
  const min = Math.max(1, Math.round(s / 60));
  if (min < 60) return `~${String(min)} min`;
  const h = Math.floor(min / 60);
  const m = min % 60;
  return m ? `~${String(h)} h ${String(m)} min` : `~${String(h)} h`;
}

/** Texto curto do aviso para um download de `n` capítulos. */
export function pacingNotice(n: number): string {
  return `Para o site não bloquear, baixamos 1 capítulo por vez, em lotes de ${String(BATCH_SIZE)} com pausa de ~1,5 min entre eles. ${String(n)} capítulo${n === 1 ? "" : "s"} ≈ ${formatDuration(estimateSeconds(n))}.`;
}
