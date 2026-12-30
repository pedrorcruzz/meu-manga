import { useEffect, useState } from "react";
import { api, type UpdateInfo } from "~/api/client";

/** Página com todas as versões (onde a pessoa baixa a nova). */
export const RELEASES_URL = "https://github.com/pedrorcruzz/meu-manga/releases";

/** Versão rodando e aviso de versão nova (o backend guarda em cache). */
export function useUpdateInfo(): UpdateInfo | null {
  const [info, setInfo] = useState<UpdateInfo | null>(null);
  useEffect(() => {
    let alive = true;
    api
      .update()
      .then((i) => alive && setInfo(i))
      .catch(() => {});
    return () => {
      alive = false;
    };
  }, []);
  return info;
}

/** "v0.0.1", ou "dev" fora da release. */
export function versionLabel(v: string | undefined): string {
  if (!v || v === "dev") return "dev";
  return `v${v.replace(/^v/, "")}`;
}
