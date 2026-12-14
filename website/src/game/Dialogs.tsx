import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import type { Tile as TileData } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { Tile } from '@/components/Tile'
import { Button } from '@/components/ui'
import { cn } from '@/lib/cn'

/** Letter picker for a joker placed on the board. */
export function JokerPicker({
  open,
  alphabet,
  onPick,
  onCancel,
}: {
  open: boolean
  alphabet: string[]
  onPick: (letter: string) => void
  onCancel: () => void
}) {
  const { t } = useTranslation()
  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={(o) => {
        if (!o) onCancel()
      }}
      title={t('game.jokerTitle')}
      description={t('game.jokerHint')}
    >
      <div className="grid grid-cols-6 gap-2 pb-2 text-[44px] sm:grid-cols-8">
        {alphabet.map((letter) => (
          <button
            key={letter}
            type="button"
            onClick={() => onPick(letter)}
            className="flex cursor-pointer justify-center rounded-md transition-transform active:scale-95"
          >
            <Tile letter={letter} />
          </button>
        ))}
      </div>
    </ResponsiveDialog>
  )
}

/** Gives every rack tile a key that stays the same while the rack does. */
function withIds(rack: TileData[]) {
  return rack.map((tile, position) => ({ tile, id: `${position}:${tile.letter}` }))
}

/** Choose tiles to swap with the bag. */
export function ExchangeDialog({
  open,
  onOpenChange,
  rack,
  bagCount,
  pending,
  onExchange,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  rack: TileData[]
  bagCount: number
  pending: boolean
  onExchange: (tiles: TileData[]) => void
}) {
  const { t } = useTranslation()
  const [chosen, setChosen] = useState<number[]>([])
  const toggle = (i: number) =>
    setChosen((c) => (c.includes(i) ? c.filter((x) => x !== i) : [...c, i]))
  // The bag must hold more tiles than are exchanged.
  const possible = chosen.length > 0 && chosen.length < bagCount

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={(o) => {
        if (!o) setChosen([])
        onOpenChange(o)
      }}
      title={t('game.exchangeTitle')}
      description={t('game.exchangeHint')}
      footer={
        <div className="flex flex-col gap-2">
          {bagCount <= 7 && (
            <p className="text-sm text-fg-muted">{t('game.exchangeTooFew', { count: bagCount })}</p>
          )}
          <Button
            size="lg"
            className="w-full"
            disabled={!possible}
            loading={pending}
            onClick={() => onExchange(chosen.flatMap((i) => (rack[i] ? [rack[i]] : [])))}
          >
            {t('game.exchangeConfirm', { count: chosen.length })}
          </Button>
        </div>
      }
    >
      {/* All seven rack tiles stay in one row: they shrink with the dialog
          width (cqw) instead of wrapping the last one onto its own line. */}
      <div className="@container py-3">
        <div className="flex justify-center gap-1.5 text-[min(48px,calc((100cqw-2.25rem)/7))]">
          {withIds(rack).map(({ tile, id }, i) => (
            <button
              key={id}
              type="button"
              aria-pressed={chosen.includes(i)}
              onClick={() => toggle(i)}
              className={cn(
                'cursor-pointer rounded-[0.16em] transition-transform',
                chosen.includes(i) ? '-translate-y-2 ring-4 ring-primary-ink' : 'opacity-90',
              )}
            >
              <Tile
                letter={tile.isJoker ? '' : tile.letter}
                score={tile.score}
                isJoker={tile.isJoker}
              />
            </button>
          ))}
        </div>
      </div>
    </ResponsiveDialog>
  )
}

/** Yes/no question before passing or giving up. */
export function ConfirmDialog({
  open,
  onOpenChange,
  title,
  description,
  confirm,
  danger = false,
  pending,
  onConfirm,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
  title: string
  description: string
  confirm: string
  danger?: boolean
  pending: boolean
  onConfirm: () => void
}) {
  const { t } = useTranslation()
  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={title}
      description={description}
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={() => onOpenChange(false)}>
            {t('common.cancel')}
          </Button>
          <Button variant={danger ? 'danger' : 'primary'} loading={pending} onClick={onConfirm}>
            {confirm}
          </Button>
        </div>
      }
    >
      <span />
    </ResponsiveDialog>
  )
}
