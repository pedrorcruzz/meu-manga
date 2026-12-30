// Ouve o backend: quando o app encerra (Encerrar da UI ou da bandeja) ou é
// desinstalado, todas as abas abertas se fecham, ou mostram a tela final se o
// navegador não deixar.

import { useEffect, useState } from "react";
import { API_BASE, type DownloadEvent } from "~/api/client";
import { ClosedScreen, tryCloseTab, type ClosedReason } from "./ClosedScreen";

export function AppLifecycle() {
  const [closed, setClosed] = useState<ClosedReason | null>(null);

  useEffect(() => {
    if (typeof window === "undefined") return;
    const es = new EventSource(`${API_BASE}/api/events`);
    es.onmessage = (m) => {
      let e: DownloadEvent;
      try {
        e = JSON.parse(m.data) as DownloadEvent;
      } catch {
        return;
      }
      if (e.type !== "app_quit" && e.type !== "app_uninstall") return;
      es.close();
      setClosed(e.type === "app_uninstall" ? "uninstall" : "quit");
      tryCloseTab();
    };
    return () => es.close();
  }, []);

  return closed ? <ClosedScreen reason={closed} /> : null;
}
