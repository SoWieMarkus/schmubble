import { Maximize2, RotateCcw, Shuffle } from 'lucide-react'
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useLanguages } from '@/api/hooks'
import type { BoardTile, Level, Placement, Preview, Tile } from '@/api/types'
import { Button } from '@/components/ui'
import { ActionButton } from '@/game/ActionButton'
import { Board } from '@/game/Board'
import { JokerPicker } from '@/game/Dialogs'
import { DragGhost } from '@/game/DragGhost'
import { useDraft } from '@/game/draft'
import { cellKey, parseLayout } from '@/game/geometry'
import { previewText } from '@/game/moveErrors'
import { PuzzleBurst, type PuzzleMove } from '@/game/PuzzleBurst'
import { Rack } from '@/game/Rack'
import { useDraftTiles, useMoveBuilder } from '@/game/useMoveBuilder'
import { usePreview } from '@/game/usePreview'
import { cn } from '@/lib/cn'

export interface PuzzlePosition {
  language: string
  board: Level['board']
  rack: Tile[]
}

/**
 * Clears the draft and shows the whole board after a move was played with
 * the score it got, and celebrates a bingo or a 67.
 */
export type PlayedCallback = (score: number) => void

/**
 * The board, rack and controls of a one move puzzle: a level or a daily
 * challenge. Pages add what differs around it: the panel above the rack
 * (medals or nothing), the result of the last move and what happens on play.
 */
export function PuzzlePlay({
  position,
  draftKey,
  previewKey,
  previewMove,
  hint,
  renderPanel,
  result,
  onDraftStart,
  submitting,
  onSubmit,
  resultAction,
  aside,
  show,
}: {
  position: PuzzlePosition
  /** Where the draft is kept in localStorage. */
  draftKey: string
  previewKey: readonly unknown[]
  previewMove: (placements: Placement[], signal?: AbortSignal) => Promise<Preview>
  /** Status text while nothing is placed. */
  hint: string
  /** Shown above the status while no result is shown, gets the score of the preview. */
  renderPanel?: (previewScore: number | null) => ReactNode
  /** The outcome of the last move. It is hidden as soon as a new move starts. */
  result: ReactNode | null
  onDraftStart: () => void
  submitting: boolean
  onSubmit: (placements: Placement[], played: PlayedCallback) => void
  /** Replaces the play button while the result is shown, for example "next". */
  resultAction?: ReactNode
  /** Side panel on large screens. */
  aside?: ReactNode
  /** A saved move to lay out on the board, like the best one; again whenever at changes. */
  show?: { placements: Placement[]; at: number } | null
}) {
  const { t } = useTranslation()
  const languages = useLanguages()
  const alphabet = languages.data?.find((l) => l.code === position.language)?.alphabet ?? []
  const { board, rack } = position

  const layout = useMemo(
    () => parseLayout(board.layout, board.width, board.height),
    [board.layout, board.width, board.height],
  )
  // The board takes tiles of games, which know the move that placed them.
  const tiles: BoardTile[] = useMemo(
    () => board.tiles.map((x) => ({ ...x, turnNumber: 0 })),
    [board.tiles],
  )
  const occupied = useMemo(() => new Set(tiles.map((x) => cellKey(x.row, x.column))), [tiles])
  const { draft, dispatch, clear } = useDraft(draftKey, rack)
  const { draftTiles, placements, jokersOpen } = useDraftTiles(draft, rack)
  const { preview } = usePreview(previewKey, previewMove, placements, !jokersOpen)
  const { container, rackRef, pz, drag, bind, jokerKey, setJokerKey } = useMoveBuilder({
    layout,
    occupied,
    rack,
    draft,
    dispatch,
  })

  // The tap on the best score lays that move out again and shows the whole board.
  const shownAt = useRef<number | null>(null)
  useEffect(() => {
    if (!show || shownAt.current === show.at) return
    shownAt.current = show.at
    dispatch({ type: 'lay', rack, placements: show.placements })
    pz.showAll()
  }, [show, rack, dispatch, pz])

  const hasDraft = draftTiles.length > 0
  // A new try starts with the first tile: the result makes room for the
  // preview and is dropped, so recalling the tiles does not bring it back.
  const hasResult = result !== null
  useEffect(() => {
    if (hasDraft && hasResult) onDraftStart()
  }, [hasDraft, hasResult, onDraftStart])
  const shown = hasDraft ? null : result
  const lastDraft = draftTiles.at(-1)
  const badge =
    preview && lastDraft ? (
      <span
        className={cn(
          'inline-flex h-[1.7em] min-w-[1.7em] items-center justify-center rounded-full px-[0.45em] font-semibold shadow-md tabular',
          preview.valid ? 'bg-primary text-on-primary' : 'bg-danger text-white',
        )}
      >
        {preview.valid ? preview.score : '!'}
      </span>
    ) : null

  let status: ReactNode
  if (jokersOpen) status = t('game.moveErrors.chooseJoker')
  else if (hasDraft) status = preview ? previewText(preview, t, false) : '…'
  else if (draft.selected !== null) status = t('game.tapHint')
  else status = hint

  // Toasts at the bottom, like the result of a move, sit just above this panel.
  const panelRef = useRef<HTMLDivElement | null>(null)
  useEffect(() => {
    const panel = panelRef.current
    if (!panel) return undefined
    const root = document.documentElement
    const observer = new ResizeObserver(() =>
      root.style.setProperty('--toast-bottom', `${panel.offsetHeight + 12}px`),
    )
    observer.observe(panel)
    return () => {
      observer.disconnect()
      root.style.removeProperty('--toast-bottom')
    }
  }, [])

  const [played, setPlayed] = useState<PuzzleMove | null>(null)
  const submit = () =>
    onSubmit(placements, (score) => {
      setPlayed({ at: Date.now(), placements, score })
      clear()
      pz.showAll()
    })

  return (
    <>
      <div className="flex min-h-0 flex-1">
        <div className="flex min-w-0 flex-1 flex-col">
          <div className="relative min-h-0 flex-1 p-2 sm:p-4">
            <Board
              container={container}
              layout={layout}
              view={pz.view}
              animating={pz.animating}
              handlers={pz.handlers}
              tiles={tiles}
              lastTurn={null}
              flip={null}
              draft={draftTiles}
              drag={drag}
              bind={bind}
              badge={badge}
              badgeAt={lastDraft ? { row: lastDraft.row, col: lastDraft.col } : null}
              placing={draft.selected !== null}
            />
          </div>
          <div ref={panelRef} className="border-t border-line bg-surface safe-bottom">
            {shown ?? (
              <>
                {renderPanel && (
                  <div className="mx-auto max-w-xl">
                    {renderPanel(preview?.valid ? preview.score : null)}
                  </div>
                )}
                <div
                  className={cn(
                    'min-h-6 truncate px-4 text-center text-sm',
                    renderPanel ? '' : 'pt-2',
                    preview && !preview.valid && hasDraft ? 'text-danger' : 'text-fg-muted',
                  )}
                  aria-live="polite"
                >
                  {status}
                </div>
              </>
            )}
            <Rack
              rackRef={rackRef}
              rack={rack}
              order={draft.order}
              selected={draft.selected}
              drag={drag}
              bind={bind}
            />
            <div className="mx-auto flex max-w-xl items-center gap-1 px-2 pb-2">
              {hasDraft ? (
                <ActionButton
                  icon={<RotateCcw className="size-5" />}
                  label={t('game.recall')}
                  onClick={() => dispatch({ type: 'recall' })}
                />
              ) : (
                <ActionButton
                  icon={<Shuffle className="size-5" />}
                  label={t('game.shuffle')}
                  onClick={() => dispatch({ type: 'shuffle' })}
                />
              )}
              <ActionButton
                icon={<Maximize2 className="size-5" />}
                label={t('levels.overview')}
                onClick={pz.showAll}
              />
              {shown && resultAction ? (
                resultAction
              ) : (
                <Button
                  size="lg"
                  className="mx-1 flex-1"
                  disabled={preview?.valid !== true}
                  loading={submitting}
                  onClick={submit}
                >
                  {preview?.valid ? t('game.playScore', { count: preview.score }) : t('game.play')}
                </Button>
              )}
            </div>
          </div>
        </div>
        {aside && (
          <aside className="flex w-[340px] shrink-0 flex-col overflow-y-auto border-l border-line bg-surface p-4">
            {aside}
          </aside>
        )}
      </div>

      <DragGhost drag={drag} />
      <PuzzleBurst move={played} rack={rack} onDone={() => setPlayed(null)} />
      <JokerPicker
        open={jokerKey !== null}
        alphabet={alphabet}
        onPick={(letter) => {
          if (jokerKey) dispatch({ type: 'joker', key: jokerKey, letter })
          setJokerKey(null)
        }}
        onCancel={() => {
          if (jokerKey && !draft.placed[jokerKey]?.letter)
            dispatch({ type: 'return', key: jokerKey })
          setJokerKey(null)
        }}
      />
    </>
  )
}
