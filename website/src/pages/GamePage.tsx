import {
  ArrowLeft,
  Flag,
  History as HistoryIcon,
  Maximize2,
  MoreHorizontal,
  Repeat2,
  RotateCcw,
  Shuffle,
  SkipForward,
} from 'lucide-react'
import { DropdownMenu } from 'radix-ui'
import {
  type ReactNode,
  Suspense,
  lazy,
  useCallback,
  useEffect,
  useMemo,
  useRef,
  useState,
} from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { useGame, useLanguages, useMoves, usePlay } from '@/api/hooks'
import type { Game, MoveBody, Placement, Preview, Tile as TileData } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { Tile, TileBack } from '@/components/Tile'
import { Button, EmptyState, FullPageSpinner, IconButton } from '@/components/ui'
import { BingoBurst } from '@/game/Bingo'
import { Board, type DraftTile } from '@/game/Board'
import { useLandingFlip } from '@/game/useLandingFlip'
import {
  CELL,
  boardSize,
  cellAt,
  cellCenter,
  cellKey,
  parseKey,
  parseLayout,
} from '@/game/geometry'
import { ConfirmDialog, ExchangeDialog, JokerPicker } from '@/game/Dialogs'
import { useDraft } from '@/game/draft'
import { History, PlayerList, PlayerStrip } from '@/game/Players'
import { RACK_TILE, Rack } from '@/game/Rack'
import { rackIndexAt } from '@/game/rackIndex'
import { FOCUS_ZOOM, usePanZoom } from '@/game/usePanZoom'
import { usePreview } from '@/game/usePreview'
import { type DragSource, type DropTarget, useTileDrag } from '@/game/useTileDrag'
import { WaitingRoom } from '@/game/WaitingRoom'
import { errorMessage } from '@/i18n'
import type en from '@/i18n/en'
import { cn } from '@/lib/cn'
import { playerName } from '@/lib/games'
import { useMediaQuery } from '@/lib/hooks'
import { canAnimate3D } from '@/lib/webgl'

const TileRain = lazy(() => import('@/three/TileRain'))

type TFn = ReturnType<typeof useTranslation>['t']
type MoveErrorCode = Exclude<keyof typeof en.game.moveErrors, 'not_connected_first' | 'chooseJoker'>

/** Below this cell size on screen, placing a tile zooms in automatically. */
const AUTO_ZOOM_BELOW = 36
/** Distance from the board edge where a dragged tile scrolls the board. */
const EDGE = 36

const moveErrorCodes = new Set<string>([
  'no_tiles',
  'too_many_tiles',
  'unknown_letter',
  'tile_not_in_rack',
  'outside_board',
  'cell_occupied',
  'duplicate_cell',
  'not_in_line',
  'not_contiguous',
  'not_connected',
  'word_too_short',
  'invalid_word',
  'invalid_joker',
  'invalid_placement',
])

function isMoveErrorCode(code: string | undefined): code is MoveErrorCode {
  return code !== undefined && moveErrorCodes.has(code)
}

function vibrate() {
  try {
    navigator.vibrate(8)
  } catch {
    // Not supported, never mind.
  }
}

/** Text for a rejected move: placement codes have their own texts. */
function moveError(err: unknown, t: TFn): string {
  if (err instanceof ApiError && err.status === 422 && isMoveErrorCode(err.code)) {
    return t(`game.moveErrors.${err.code}`, { word: '' })
  }
  return errorMessage(err)
}

function previewText(p: Preview, t: TFn, firstMove: boolean): string {
  if (p.valid) return p.words.map((w) => `${w.word} ${w.score}`).join(' · ')
  const code = p.error?.code
  if (code === 'not_connected' && firstMove) return t('game.moveErrors.not_connected_first')
  if (code === 'invalid_word')
    return t('game.moveErrors.invalid_word', { word: p.error?.word ?? '' })
  return isMoveErrorCode(code)
    ? t(`game.moveErrors.${code}`, { word: '' })
    : t('game.moveErrors.invalid_placement')
}

function ActionButton({
  icon,
  label,
  onClick,
  disabled,
}: {
  icon: ReactNode
  label: string
  onClick: () => void
  disabled?: boolean
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      disabled={disabled}
      className="flex h-12 w-14 shrink-0 cursor-pointer flex-col items-center justify-center gap-0.5 rounded-md text-[11px] font-medium text-fg-muted transition-colors hover:bg-surface-2 hover:text-fg disabled:cursor-not-allowed disabled:opacity-40"
    >
      {icon}
      <span className="max-w-full truncate">{label}</span>
    </button>
  )
}

const menuItem =
  'flex cursor-pointer items-center gap-2 rounded-md px-3 py-2.5 text-sm outline-none data-highlighted:bg-surface-2 data-disabled:opacity-40'

/** Tiles rain once when the player has won a game, the first time they see it. */
function Celebration({ gameId, words }: { gameId: number; words: string[] }) {
  const [raining, setRaining] = useState(() => {
    if (!canAnimate3D()) return false
    try {
      const key = `celebrated:${gameId}`
      if (localStorage.getItem(key)) return false
      localStorage.setItem(key, '1')
    } catch {
      // Without storage it may rain again next time, that is fine.
    }
    return true
  })
  if (!raining) return null
  const letters = Array.from(words.join('') || 'SCHMUBBLE')
  return (
    <Suspense fallback={null}>
      <TileRain letters={letters} onDone={() => setRaining(false)} />
    </Suspense>
  )
}

/** The board, rack and actions of a running or finished game. */
function Play({ game }: { game: Game }) {
  const { t } = useTranslation()
  const desktop = useMediaQuery('(min-width: 1024px)')
  const languages = useLanguages()
  const moves = useMoves(game.id)
  const play = usePlay(game.id)

  const layout = useMemo(
    () => parseLayout(game.board.layout, game.board.width, game.board.height),
    [game.board.layout, game.board.width, game.board.height],
  )
  const size = boardSize(layout)
  const occupied = useMemo(
    () => new Set(game.board.tiles.map((x) => cellKey(x.row, x.column))),
    [game.board.tiles],
  )
  const { draft, dispatch, clear } = useDraft(game.id, game.rack)

  const me = game.players.find((p) => p.id === game.myPlayerId)
  const running = game.state === 'in_progress'
  const canMove = running && me?.active === true
  const myTurn = canMove && game.currentPlayerId === game.myPlayerId
  const current = game.players.find((p) => p.id === game.currentPlayerId)
  const alphabet = languages.data?.find((l) => l.code === game.language)?.alphabet ?? []

  // A move of somebody else may take cells of the draft: those tiles go back.
  useEffect(() => {
    const taken = Object.keys(draft.placed).filter((k) => occupied.has(k))
    if (taken.length > 0) dispatch({ type: 'drop', keys: taken })
  }, [occupied, draft.placed, dispatch])

  const draftTiles: DraftTile[] = useMemo(
    () =>
      Object.entries(draft.placed).flatMap(([key, p]) => {
        const tile = game.rack[p.rack]
        if (!tile) return []
        const { row, col } = parseKey(key)
        return [{ key, row, col, rack: p.rack, tile, letter: p.letter }]
      }),
    [draft.placed, game.rack],
  )
  const placements: Placement[] = draftTiles.map((d) => ({
    row: d.row,
    column: d.col,
    letter: d.tile.isJoker ? (d.letter ?? '') : d.tile.letter,
    isJoker: d.tile.isJoker,
  }))
  const jokersOpen = draftTiles.some((d) => d.tile.isJoker && !d.letter)
  const { preview } = usePreview(game.id, game.version, placements, canMove && !jokersOpen)

  // ------------------------------------------------------------ viewport --
  const container = useRef<HTMLDivElement | null>(null)
  const rackRef = useRef<HTMLDivElement | null>(null)
  const [jokerKey, setJokerKey] = useState<string | null>(null)

  // The tap handler of the board needs place(), which needs the viewport.
  const placeRef = useRef<(rack: number, cell: { row: number; col: number }) => void>(
    () => undefined,
  )
  const onBoardTap = useCallback(
    (point: { x: number; y: number }) => {
      const cell = cellAt(layout, point.x, point.y)
      if (!cell || draft.selected === null) return
      const key = cellKey(cell.row, cell.col)
      if (occupied.has(key) || draft.placed[key]) return
      placeRef.current(draft.selected, cell)
    },
    [layout, draft.selected, draft.placed, occupied],
  )
  // A pinch cancels a tile drag. The drag is created below, hence the ref.
  const cancelDrag = useRef<() => void>(() => undefined)
  const onPinchStart = useCallback(() => cancelDrag.current(), [])
  const pz = usePanZoom(container, {
    width: size.width,
    height: size.height,
    onTap: onBoardTap,
    onPinchStart,
  })
  const { fit, view, focus, showAll, nudge, toBoard } = pz

  const place = useCallback(
    (rack: number, cell: { row: number; col: number }) => {
      const key = cellKey(cell.row, cell.col)
      dispatch({ type: 'place', rack, key })
      vibrate()
      if (game.rack[rack]?.isJoker) setJokerKey(key)
      // Small boards on phones zoom in to where the word grows.
      if (CELL * fit < AUTO_ZOOM_BELOW && view.scale < fit * 1.2) {
        focus(cellCenter(cell.row, cell.col), FOCUS_ZOOM)
      }
    },
    [dispatch, game.rack, fit, view.scale, focus, setJokerKey],
  )
  useEffect(() => {
    placeRef.current = place
  }, [place])

  // ---------------------------------------------------------------- drag --
  const resolve = useCallback(
    (x: number, y: number, source: DragSource): DropTarget => {
      const rackEl = rackRef.current
      if (rackEl) {
        const r = rackEl.getBoundingClientRect()
        if (y >= r.top - 24 && y <= r.bottom + 24 && x >= r.left && x <= r.right) {
          const dragged = source.kind === 'rack' ? source.rack : null
          return { kind: 'rack', index: rackIndexAt(rackEl, x, dragged) }
        }
      }
      const boardEl = container.current
      if (!boardEl) return null
      const r = boardEl.getBoundingClientRect()
      if (x < r.left || x > r.right || y < r.top || y > r.bottom) return null
      const p = toBoard(x, y)
      const cell = cellAt(layout, p.x, p.y)
      if (!cell) return null
      const key = cellKey(cell.row, cell.col)
      if (occupied.has(key)) return null
      if (draft.placed[key] && !(source.kind === 'board' && source.key === key)) return null
      return { kind: 'cell', key }
    },
    [layout, occupied, draft.placed, toBoard],
  )

  const onDrop = useCallback(
    (source: DragSource, target: DropTarget) => {
      if (!target) return
      if (source.kind === 'rack') {
        if (target.kind === 'cell') place(source.rack, parseKey(target.key))
        else dispatch({ type: 'reorder', rack: source.rack, index: target.index })
        return
      }
      if (target.kind === 'cell') {
        dispatch({ type: 'move', from: source.key, to: target.key })
        vibrate()
      } else {
        dispatch({ type: 'return', key: source.key, index: target.index })
      }
    },
    [place, dispatch],
  )

  const onTileTap = useCallback(
    (source: DragSource) => {
      if (source.kind === 'board') dispatch({ type: 'return', key: source.key })
      else dispatch({ type: 'select', rack: draft.selected === source.rack ? null : source.rack })
    },
    [dispatch, draft.selected],
  )

  const { drag, bind, refresh, cancel } = useTileDrag({ resolve, onDrop, onTap: onTileTap })
  useEffect(() => {
    cancelDrag.current = cancel
  }, [cancel])

  // Holding a tile near the edge of the board scrolls the board.
  const dragPoint = useRef<{ x: number; y: number } | null>(null)
  useEffect(() => {
    dragPoint.current = drag ? { x: drag.x, y: drag.y } : null
  }, [drag])
  const dragging = drag !== null
  useEffect(() => {
    if (!dragging) return undefined
    const id = setInterval(() => {
      const p = dragPoint.current
      const el = container.current
      if (!p || !el) return
      const r = el.getBoundingClientRect()
      if (p.x < r.left || p.x > r.right || p.y < r.top || p.y > r.bottom) return
      const dx = p.x < r.left + EDGE ? 7 : p.x > r.right - EDGE ? -7 : 0
      const dy = p.y < r.top + EDGE ? 7 : p.y > r.bottom - EDGE ? -7 : 0
      if (dx !== 0 || dy !== 0) {
        nudge(dx, dy)
        refresh()
      }
    }, 16)
    return () => clearInterval(id)
  }, [dragging, nudge, refresh])

  // -------------------------------------------------------------- moves --
  const [exchanging, setExchanging] = useState(false)
  const [passing, setPassing] = useState(false)
  const [forfeiting, setForfeiting] = useState(false)
  const [historyOpen, setHistoryOpen] = useState(false)

  const submit = (body: MoveBody, after?: () => void) =>
    play.mutate(body, {
      onSuccess: (g) => {
        after?.()
        if (body.type === 'place') {
          clear()
          vibrate()
          toast.success(t('game.scored', { count: g.lastMove?.score ?? 0 }))
          showAll()
        }
      },
      onError: (err) => toast.error(moveError(err, t)),
    })

  // ------------------------------------------------------------- render --
  const lastTurn = game.lastMove?.type === 'place' ? game.lastMove.turnNumber : null
  const flip = useLandingFlip(game)
  const lastDraft = draftTiles.at(-1)
  const hasDraft = draftTiles.length > 0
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

  let status: ReactNode = null
  if (!canMove) status = me?.active === false ? t('game.result.forfeited') : null
  else if (jokersOpen) status = t('game.moveErrors.chooseJoker')
  else if (hasDraft) status = preview ? previewText(preview, t, game.board.tiles.length === 0) : '…'
  else if (draft.selected !== null) status = t('game.tapHint')
  else if (!myTurn) status = t('game.waitingFor', { name: current ? playerName(current, t) : '?' })
  else status = t('game.placeHint')

  const finished = game.state === 'completed' || game.state === 'abandoned'
  const winners = game.players.filter((p) => p.won)
  const iWon = game.state === 'completed' && winners.some((p) => p.id === game.myPlayerId)
  let resultText = t('game.result.lost', { name: winners[0] ? playerName(winners[0], t) : '?' })
  if (game.state === 'abandoned') resultText = t('game.result.abandoned')
  else if (winners.length > 1) resultText = t('game.result.draw')
  else if (winners[0]?.id === game.myPlayerId) resultText = t('game.result.won')

  const controls = finished ? (
    <div className="flex flex-col items-center gap-3 border-t border-line bg-surface px-4 pt-4 pb-4 safe-bottom">
      <div className="font-display text-2xl font-semibold">{resultText}</div>
      <div className="flex gap-2">
        <Button variant="secondary" onClick={() => setHistoryOpen(true)}>
          {t('game.history')}
        </Button>
        <Link
          to="/play"
          className="inline-flex h-10 items-center rounded-md bg-primary px-4 font-medium text-on-primary hover:bg-primary-hover"
        >
          {t('game.newGame')}
        </Link>
      </div>
    </div>
  ) : (
    <div className="border-t border-line bg-surface safe-bottom">
      <div
        className={cn(
          'min-h-6 truncate px-4 pt-2 text-center text-sm',
          preview && !preview.valid && hasDraft ? 'text-danger' : 'text-fg-muted',
        )}
        aria-live="polite"
      >
        {status}
      </div>
      <Rack
        rackRef={rackRef}
        rack={game.rack}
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
          icon={<Repeat2 className="size-5" />}
          label={t('game.exchange')}
          onClick={() => setExchanging(true)}
          disabled={!myTurn || game.bagCount === 0}
        />
        <ActionButton
          icon={<SkipForward className="size-5" />}
          label={t('game.pass')}
          onClick={() => setPassing(true)}
          disabled={!myTurn}
        />
        <Button
          size="lg"
          className="mx-1 flex-1"
          disabled={!myTurn || preview?.valid !== true}
          loading={play.isPending}
          onClick={() => submit({ type: 'place', placements })}
        >
          {preview?.valid ? t('game.playScore', { count: preview.score }) : t('game.play')}
        </Button>
        <DropdownMenu.Root>
          <DropdownMenu.Trigger asChild>
            <IconButton label={t('game.more')} className="size-12">
              <MoreHorizontal className="size-5" />
            </IconButton>
          </DropdownMenu.Trigger>
          <DropdownMenu.Portal>
            <DropdownMenu.Content
              align="end"
              side="top"
              sideOffset={6}
              className="z-50 min-w-48 rounded-lg border border-line bg-surface p-1 shadow-overlay"
            >
              <DropdownMenu.Item onSelect={showAll} className={menuItem}>
                <Maximize2 className="size-4" />
                {t('game.showAll')}
              </DropdownMenu.Item>
              {!desktop && (
                <DropdownMenu.Item onSelect={() => setHistoryOpen(true)} className={menuItem}>
                  <HistoryIcon className="size-4" />
                  {t('game.history')}
                </DropdownMenu.Item>
              )}
              <DropdownMenu.Item
                disabled={!canMove}
                onSelect={() => setForfeiting(true)}
                className={cn(menuItem, 'text-danger data-highlighted:bg-danger-soft')}
              >
                <Flag className="size-4" />
                {t('game.forfeit')}
              </DropdownMenu.Item>
            </DropdownMenu.Content>
          </DropdownMenu.Portal>
        </DropdownMenu.Root>
      </div>
    </div>
  )

  return (
    <>
      <BingoBurst game={game} />
      {iWon && (
        <Celebration gameId={game.id} words={game.lastMove?.words.map((w) => w.word) ?? []} />
      )}
      <div className="flex min-h-0 flex-1">
        <div className="flex min-w-0 flex-1 flex-col">
          <div className="relative min-h-0 flex-1 p-2 sm:p-4">
            <Board
              container={container}
              layout={layout}
              view={view}
              animating={pz.animating}
              handlers={pz.handlers}
              tiles={game.board.tiles}
              lastTurn={lastTurn}
              flip={flip}
              draft={draftTiles}
              drag={drag}
              bind={bind}
              badge={badge}
              badgeAt={lastDraft ? { row: lastDraft.row, col: lastDraft.col } : null}
              placing={draft.selected !== null}
            />
          </div>
          {controls}
        </div>
        {desktop && (
          <aside className="flex w-[340px] shrink-0 flex-col gap-4 overflow-y-auto border-l border-line bg-surface p-4">
            <PlayerList game={game} />
            <div className="flex items-center gap-2 text-sm text-fg-muted">
              <TileBack className="text-[18px]" />
              {t('game.bag', { count: game.bagCount })}
            </div>
            <div>
              <h2 className="mb-1 text-sm font-semibold tracking-wide text-fg-muted uppercase">
                {t('game.history')}
              </h2>
              <History moves={moves.data ?? []} players={game.players} />
            </div>
          </aside>
        )}
      </div>

      {drag && (
        <div
          className="pointer-events-none fixed z-50 -translate-x-1/2 -translate-y-1/2 drop-shadow-xl"
          style={{
            left: drag.x,
            top: drag.y,
            fontSize: drag.touch ? `calc(${RACK_TILE} * 1.25)` : RACK_TILE,
          }}
        >
          <Tile
            letter={drag.tile.isJoker ? '' : drag.tile.letter}
            score={drag.tile.score}
            isJoker={drag.tile.isJoker}
            className="scale-105 -rotate-3"
          />
        </div>
      )}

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
      <ExchangeDialog
        open={exchanging}
        onOpenChange={setExchanging}
        rack={game.rack}
        bagCount={game.bagCount}
        pending={play.isPending}
        onExchange={(tiles: TileData[]) =>
          submit(
            {
              type: 'exchange',
              tiles: tiles.map((x) => ({ letter: x.letter, isJoker: x.isJoker })),
            },
            () => {
              setExchanging(false)
              clear()
            },
          )
        }
      />
      <ConfirmDialog
        open={passing}
        onOpenChange={setPassing}
        title={t('game.passTitle')}
        description={t('game.passHint')}
        confirm={t('game.pass')}
        pending={play.isPending}
        onConfirm={() => submit({ type: 'pass' }, () => setPassing(false))}
      />
      <ConfirmDialog
        open={forfeiting}
        onOpenChange={setForfeiting}
        title={t('game.forfeitTitle')}
        description={t('game.forfeitHint')}
        confirm={t('game.forfeit')}
        danger
        pending={play.isPending}
        onConfirm={() => submit({ type: 'forfeit' }, () => setForfeiting(false))}
      />
      <ResponsiveDialog open={historyOpen} onOpenChange={setHistoryOpen} title={t('game.history')}>
        <PlayerList game={game} />
        <div className="mt-4">
          <History moves={moves.data ?? []} players={game.players} />
        </div>
      </ResponsiveDialog>
    </>
  )
}

export default function GamePage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const gameId = Number(id)
  const game = useGame(gameId)

  // The board takes every touch, the page itself must not bounce or reload.
  useEffect(() => {
    const prev = document.body.style.overscrollBehavior
    document.body.style.overscrollBehavior = 'none'
    return () => {
      document.body.style.overscrollBehavior = prev
    }
  }, [])

  let content: ReactNode
  if (game.isPending) content = <FullPageSpinner />
  else if (game.isError) {
    const code = game.error instanceof ApiError ? game.error.code : undefined
    content = (
      <EmptyState
        title={code === 'not_a_player' ? t('errors.not_a_player') : errorMessage(game.error)}
      />
    )
  } else if (game.data.state === 'waiting_for_players') content = <WaitingRoom game={game.data} />
  else content = <Play key={game.data.id} game={game.data} />

  const g = game.data
  return (
    <div className="flex h-dvh flex-col overflow-hidden">
      <header className="flex shrink-0 items-center gap-2 border-b border-line bg-bg/90 px-2 py-1.5 safe-top backdrop-blur lg:px-4">
        <Link
          to="/play"
          aria-label={t('game.backToGames')}
          className="inline-flex size-10 shrink-0 items-center justify-center rounded-md text-fg-muted hover:bg-surface-2 hover:text-fg"
        >
          <ArrowLeft className="size-5" />
        </Link>
        {g && g.state !== 'waiting_for_players' && (
          <>
            {/* On large screens the side panel shows the players instead. */}
            <div className="flex min-w-0 flex-1 lg:hidden">
              <PlayerStrip game={g} />
            </div>
            <div
              className="flex shrink-0 items-center gap-1 pr-1 text-sm text-fg-muted tabular lg:hidden"
              title={t('game.bag', { count: g.bagCount })}
            >
              <TileBack className="text-[16px]" />
              {g.bagCount}
            </div>
          </>
        )}
      </header>
      {content}
    </div>
  )
}
