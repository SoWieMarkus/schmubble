import type { ReactNode } from 'react'

import { cn } from '@/lib/cn'

/** A small icon button with a label below, in the action row under the rack. */
export function ActionButton({
  icon,
  label,
  onClick,
  disabled,
  highlight,
}: {
  icon: ReactNode
  label: string
  onClick: () => void
  disabled?: boolean
  /** Points the player to this action, for example when no word fits. */
  highlight?: boolean
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className={cn(
        'flex h-12 w-14 shrink-0 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-md text-[11px] font-medium text-fg-muted transition-colors hover:bg-surface-2 hover:text-fg disabled:cursor-not-allowed disabled:opacity-40',
        highlight && 'bg-primary-soft text-on-primary-soft ring-2 ring-primary-ink',
      )}
    >
      {icon}
      <span className="max-w-full truncate">{label}</span>
    </button>
  )
}
