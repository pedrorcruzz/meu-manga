// Estado do backend consultado de tempos em tempos: hoje, só o bloqueio
// temporário (um site pediu para esperar). Polling a cada 20 s + ao focar.

import {
  createContext,
  useCallback,
  useContext,
  useEffect,
  useState,
} from 'react'
import type { ReactNode } from 'react'
import { api, type BlockInfo } from '~/api/client'

/** Bloqueio temporário ativo, ou null. */
const BlockContext = createContext<BlockInfo | null>(null)

export function useBlock(): BlockInfo | null {
  return useContext(BlockContext)
}

export function StatusProvider({ children }: { children: ReactNode }) {
  const [block, setBlock] = useState<BlockInfo | null>(null)

  const check = useCallback(() => {
    api
      .health()
      .then((h) => setBlock(h.block ?? null))
      .catch(() => {}) // falha de rede: mantém o estado anterior
  }, [])

  useEffect(() => {
    check()
    const id = setInterval(check, 20_000)
    window.addEventListener('focus', check)
    return () => {
      clearInterval(id)
      window.removeEventListener('focus', check)
    }
  }, [check])

  return <BlockContext.Provider value={block}>{children}</BlockContext.Provider>
}
