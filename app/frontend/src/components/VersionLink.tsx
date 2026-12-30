// "Meu Mangá v0.0.1" clicável: abre a página de versões (Releases) no GitHub.
// Quando saiu uma nova, ganha o aviso "nova v0.0.2" e leva direto para ela.

import { ArrowUpCircle } from "lucide-react";
import {
  RELEASES_URL,
  useUpdateInfo,
  versionLabel,
} from "~/hooks/useUpdateInfo";

export function VersionLink({ className = "" }: { className?: string }) {
  const info = useUpdateInfo();
  const href = info?.url || RELEASES_URL;
  return (
    <a
      href={href}
      target="_blank"
      rel="noreferrer"
      title={
        info?.available
          ? `Baixar a versão ${info.latest}`
          : "Ver as versões do Meu Mangá"
      }
      className={`inline-flex items-center gap-1.5 transition-colors hover:text-neutral-300 ${className}`}
    >
      <span>Meu Mangá {versionLabel(info?.current)}</span>
      {info?.available && (
        <span className="inline-flex items-center gap-1 rounded border border-emerald-800/60 bg-emerald-950/50 px-1.5 py-0.5 font-mono text-[10px] text-emerald-300">
          <ArrowUpCircle size={10} aria-hidden="true" />
          nova v{info.latest}
        </span>
      )}
    </a>
  );
}
