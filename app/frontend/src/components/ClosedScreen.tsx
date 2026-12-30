// Tela final, quando o app encerrou (ou foi desinstalado) e o navegador não
// deixou a aba se fechar sozinha.

import { createPortal } from "react-dom";

export type ClosedReason = "quit" | "uninstall";

export function ClosedScreen({ reason }: { reason: ClosedReason }) {
  return createPortal(
    <div className="fixed inset-0 z-[100] flex h-screen w-screen flex-col items-center justify-center bg-black px-6 text-center">
      <h1 className="retro-title bg-gradient-to-b from-white to-neutral-400 bg-clip-text text-4xl font-bold uppercase tracking-[0.15em] text-transparent sm:text-5xl">
        {reason === "uninstall"
          ? "Meu Mangá desinstalado"
          : "Programa encerrado"}
      </h1>
      <p className="retro-title mt-6 text-sm uppercase tracking-[0.25em] text-neutral-400">
        Você já pode fechar esta aba
      </p>
      {reason === "uninstall" && (
        <p className="mt-4 max-w-md text-xs text-neutral-500">
          Os mangás que você baixou continuam na pasta deles.
        </p>
      )}
    </div>,
    document.body,
  );
}

/** Tenta fechar a aba. O navegador só deixa quando foi o app que a abriu (ou
 *  ela não navegou); senão a ClosedScreen fica no lugar. */
export function tryCloseTab() {
  try {
    window.close();
  } catch {
    // sem permissão: fica a tela final
  }
}
