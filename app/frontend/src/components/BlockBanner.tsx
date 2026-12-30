// Aviso app-wide de bloqueio temporário: um site recebeu acessos demais e pediu
// para esperar. Não há nada a resolver; os downloads voltam sozinhos.

import { Hourglass } from 'lucide-react'
import { useBlock } from '~/context/status'

export function BlockBanner() {
  const block = useBlock()
  if (!block?.active) return null

  return (
    <div className="border-b border-rose-800/60 bg-rose-950/50 px-4 py-3">
      <div className="mx-auto flex max-w-5xl items-start gap-3">
        <Hourglass
          size={16}
          className="mt-0.5 shrink-0 text-rose-400"
          aria-hidden="true"
        />
        <p className="text-sm text-rose-200/80">
          <span className="font-semibold text-rose-200">
            Um site pediu para esperar até {block.rawTime || 'mais tarde'}.
          </span>{' '}
          Seus downloads não pararam: continuam sozinhos depois desse horário, de
          onde estavam.
        </p>
      </div>
    </div>
  )
}
