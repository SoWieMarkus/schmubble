import { cn } from '@/lib/cn'

import { Tile } from './Tile'

/** The wordmark: one tile and the name in the display serif. */
export function Logo({ className }: { className?: string }) {
  return (
    <span className={cn('inline-flex items-center gap-2', className)}>
      <Tile letter="S" score={1} className="text-[28px]" />
      <span className="font-serif text-xl font-semibold tracking-tight text-fg">schmubble</span>
    </span>
  )
}
