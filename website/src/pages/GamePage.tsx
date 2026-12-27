import {
  ArrowLeft,
  ChartNoAxesColumn,
  Check,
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
import { type ReactNode, Suspense, lazy, useLayoutEffect, useMemo, useRef, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'
import { toast } from 'sonner'

import { ApiError } from '@/api/client'
import { previewMove, useAssist, useGame, useLanguages, useMoves, usePlay } from '@/api/hooks'
import type { Game, MoveBody, Tile as TileData } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { XPAmount } from '@/components/LevelBadge'
import { TileBack } from '@/components/Tile'
import { Button, EmptyState, FullPageSpinner, IconButton, SectionTitle } from '@/components/ui'
import { ActionButton } from '@/game/ActionButton'
import { BingoBurst } from '@/game/Bingo'
import { SixSevenBurst } from '@/game/SixSeven'
import { Board } from '@/game/Board'
import { ConfirmDialog, ExchangeDialog, JokerPicker } from '@/game/Dialogs'
import { EmoteBurst, EmoteButton } from '@/game/Emotes'
import { DragGhost } from '@/game/DragGhost'
import { useDraft } from '@/game/draft'
import { cellKey, parseLayout } from '@/game/geometry'
import { useGameGestureGuards } from '@/game/gestureGuards'
import { moveError, previewText } from '@/game/moveErrors'
import { MoveRating } from '@/game/MoveRating'
import { History, PlayerList, Scoreboard } from '@/game/Players'
import { Rack } from '@/game/Rack'
import { type ShownEmotes, useEmotes } from '@/game/useEmotes'
import { useLandingFlip } from '@/game/useLandingFlip'
import { useDraftTiles, useMoveBuilder, vibrate } from '@/game/useMoveBuilder'
import { usePreview } from '@/game/usePreview'
import { WaitingRoom } from '@/game/WaitingRoom'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { forfeitWarning, playerName, timeLeft } from '@/lib/games'
import { useMediaQuery } from '@/lib/hooks'
import { canAnimate3D } from '@/lib/webgl'

const TileRain = lazy(() => import('@/three/TileRain'))

const menuItem =
  'flex cursor-pointer items-center gap-2 rounded-md px-3 py-2.5 text-sm outline-none data-highlighted:bg-surface-2 data-disabled:opacity-40'

/** An action in the "more" sheet of small screens. */
function SheetAction({
  icon,
  danger = false,
  onClick,
  children,
}: {
  icon: ReactNode
  danger?: boolean
  onClick: () => void
  children: ReactNode
}) {
  return (
    <button
      type="button"
      onClick={onClick}
      className={cn(
        'flex min-h-12 w-full cursor-pointer items-center gap-3 text-left font-medium',
        danger && 'text-danger',
      )}
    >
      {icon}
      {children}
    </button>
  )
}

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
function Play({
  game,
  emotes,
  moreOpen,
  onMoreOpen,
}: {
  game: Game
  emotes: ShownEmotes
  /** The sheet with the moves; small screens open it from the header and find all actions there. */
  moreOpen: boolean
  onMoreOpen: (open: boolean) => void
}) {
  const { t } = useTranslation()
  const desktop = useMediaQuery('(min-width: 1024px)')
  const languages = useLanguages()
  const moves = useMoves(game.id)
  const play = usePlay(game.id)

  const layout = useMemo(
    () => parseLayout(game.board.layout, game.board.width, game.board.height),
    [game.board.layout, game.board.width, game.board.height],
  )
  const occupied = useMemo(
    () => new Set(game.board.tiles.map((x) => cellKey(x.row, x.column))),
    [game.board.tiles],
  )
  const { draft, dispatch } = useDraft(game.id, game.rack)

  const me = game.players.find((p) => p.id === game.myPlayerId)
  const running = game.state === 'in_progress'
  const canMove = running && me?.active === true
  const myTurn = canMove && game.currentPlayerId === game.myPlayerId
  const current = game.players.find((p) => p.id === game.currentPlayerId)
  const alphabet = languages.data?.find((l) => l.code === game.language)?.alphabet ?? []
  const assist = useAssist(
    game.id,
    game.version,
    myTurn && (game.assists.moveRating || game.assists.noMove),
  )
  const noWord = myTurn && assist.data?.hasMove === false
  const best = myTurn ? assist.data?.bestScore : undefined

  const { draftTiles, placements, jokersOpen } = useDraftTiles(draft, game.rack)
  const { preview } = usePreview(
    [game.id, game.version],
    (p, signal) => previewMove(game.id, p, signal),
    placements,
    canMove && !jokersOpen,
  )

  const { container, rackRef, pz, drag, bind, cancelDrag, jokerKey, setJokerKey } = useMoveBuilder({
    layout,
    occupied,
    rack: game.rack,
    draft,
    dispatch,
  })
  const { view, showAll } = pz

  // While waiting, the player may try words on the board. Once somebody else
  // moved, whatever they laid goes back to the rack and the whole board comes
  // into view. Before paint, so the draft never covers the new tiles.
  const turn = game.lastMove?.turnNumber ?? -1
  const mover = game.lastMove?.playerId
  const seenTurn = useRef(turn)
  useLayoutEffect(() => {
    if (turn <= seenTurn.current) return
    seenTurn.current = turn
    if (mover === game.myPlayerId) return
    cancelDrag()
    dispatch({ type: 'recall' })
    setJokerKey(null)
    showAll()
  }, [turn, mover, game.myPlayerId, cancelDrag, dispatch, setJokerKey, showAll])

  // -------------------------------------------------------------- moves --
  const [exchanging, setExchanging] = useState(false)
  const [passing, setPassing] = useState(false)
  const [forfeiting, setForfeiting] = useState(false)

  const submit = (body: MoveBody, after?: () => void) =>
    play.mutate(body, {
      onSuccess: (g) => {
        after?.()
        // The new rack refills the draft (useDraft): kept tiles stay where
        // they were, drawn ones rise in.
        if (body.type === 'place') {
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
          // Grey while waiting: the move is only tried out and cannot be played yet.
          preview.valid && (myTurn ? 'bg-primary text-on-primary' : 'bg-fg-muted text-surface'),
          !preview.valid && 'bg-danger text-white',
        )}
      >
        {preview.valid ? preview.score : '!'}
      </span>
    ) : null

  // The player on turn is close to having the game given up for them by the server.
  const warning = forfeitWarning(game)
  const left = warning === null ? '' : timeLeft(warning, t)
  let status: ReactNode = null
  if (!canMove) status = me?.active === false ? t('game.result.forfeited') : null
  else if (jokersOpen) status = t('game.moveErrors.chooseJoker')
  else if (hasDraft) status = preview ? previewText(preview, t, game.board.tiles.length === 0) : '…'
  else if (draft.selected !== null) status = t('game.tapHint')
  else if (warning !== null)
    status = (
      <span className="text-danger">
        {myTurn
          ? t('game.forfeitSoonYou', { left })
          : t('game.forfeitSoon', { name: current ? playerName(current, t) : '?', left })}
      </span>
    )
  else if (!myTurn) status = t('game.waitingFor', { name: current ? playerName(current, t) : '?' })
  else if (noWord) status = <span className="font-medium text-primary-ink">{t('game.noMove')}</span>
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
      {me?.xpEarned !== undefined && me.xpEarned > 0 && (
        <span className="inline-flex items-center gap-1.5 rounded-full bg-medal-gold/15 px-3 py-1 text-sm font-medium text-fg">
          {t('levels.xpEarned')}
          <XPAmount amount={me.xpEarned} />
        </span>
      )}
      <div className="flex gap-2">
        <Button variant="secondary" onClick={() => onMoreOpen(true)}>
          <HistoryIcon className="size-4 lg:hidden" />
          {t('game.history')}
        </Button>
        {moves.data?.some((m) => m.analyzable) && (
          <Link
            to={`/games/${game.id}/analysis`}
            className="inline-flex h-10 items-center gap-2 rounded-md border border-line bg-surface px-4 font-medium hover:bg-surface-2"
          >
            <ChartNoAxesColumn className="size-4" />
            {t('analysis.title')}
          </Link>
        )}
        <Link
          to="/play"
          className="inline-flex h-10 items-center gap-2 rounded-md bg-primary px-4 font-medium text-on-primary hover:bg-primary-hover"
        >
          <ArrowLeft className="size-4 lg:hidden" />
          {desktop ? t('game.newGame') : t('common.back')}
        </Link>
      </div>
    </div>
  ) : (
    <div className="border-t border-line bg-surface safe-bottom">
      {best !== undefined && best > 0 && (
        <MoveRating score={hasDraft && preview?.valid ? preview.score : null} best={best} />
      )}
      <div
        className={cn(
          'min-h-6 truncate px-4 pt-2 text-center text-sm',
          !hasDraft || !preview || (preview.valid && !myTurn)
            ? 'text-fg-muted'
            : preview.valid
              ? 'text-fg-muted max-lg:text-primary-ink'
              : 'text-danger',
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
        drawn={draft.drawn}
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
          highlight={noWord}
        />
        <ActionButton
          icon={<SkipForward className="size-5" />}
          label={t('game.pass')}
          onClick={() => setPassing(true)}
          disabled={!myTurn}
          highlight={noWord && game.bagCount === 0}
        />
        <Button
          size="lg"
          className="mx-1 flex-1"
          disabled={!myTurn || preview?.valid !== true}
          loading={play.isPending}
          onClick={() => submit({ type: 'place', placements })}
        >
          <Check className="size-5 lg:hidden" />
          {preview?.valid ? t('game.playScore', { count: preview.score }) : t('game.play')}
        </Button>
        {/* Small screens have it in the header, like the app. */}
        {desktop && (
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
        )}
      </div>
    </div>
  )

  return (
    <>
      <BingoBurst game={game} />
      <SixSevenBurst game={game} />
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
            <EmoteBurst game={game} emotes={emotes} />
          </div>
          {controls}
        </div>
        {desktop && (
          <aside className="flex w-[340px] shrink-0 flex-col gap-4 overflow-y-auto border-l border-line bg-surface p-4">
            <PlayerList game={game} emotes={emotes} />
            <div className="flex items-center gap-2 text-sm text-fg-muted">
              <TileBack className="text-[18px]" />
              {t('game.bag', { count: game.bagCount })}
              {game.mode !== 'classic' && ` · ${t(`newGame.modes.${game.mode}.name`)}`}
            </div>
            <div>
              <h2 className="mb-1 text-sm font-semibold tracking-wide text-fg-muted uppercase">
                {t('game.history')}
              </h2>
              <History moves={moves.data ?? []} players={game.players} language={game.language} />
            </div>
          </aside>
        )}
      </div>

      <DragGhost drag={drag} />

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
      <ResponsiveDialog
        open={moreOpen}
        onOpenChange={onMoreOpen}
        title={desktop || finished ? t('game.history') : t('game.more')}
      >
        {finished ? (
          <PlayerList game={game} emotes={emotes} />
        ) : (
          <>
            <SheetAction
              icon={<Maximize2 className="size-5 text-fg-muted" />}
              onClick={() => {
                onMoreOpen(false)
                showAll()
              }}
            >
              {t('game.showAll')}
            </SheetAction>
            {canMove && (
              <SheetAction
                danger
                icon={<Flag className="size-5" />}
                onClick={() => {
                  onMoreOpen(false)
                  setForfeiting(true)
                }}
              >
                {t('game.forfeit')}
              </SheetAction>
            )}
          </>
        )}
        <div className="mt-4">
          {!finished && <SectionTitle count={moves.data?.length}>{t('game.history')}</SectionTitle>}
          <History moves={moves.data ?? []} players={game.players} language={game.language} />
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
  const emotes = useEmotes(gameId)
  const [moreOpen, setMoreOpen] = useState(false)

  // The board takes every touch, the page must not bounce, reload or go back.
  useGameGestureGuards()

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
  else
    content = (
      <Play
        key={game.data.id}
        game={game.data}
        emotes={emotes.shown}
        moreOpen={moreOpen}
        onMoreOpen={setMoreOpen}
      />
    )

  const g = game.data
  return (
    <div className="flex h-dvh flex-col overflow-hidden">
      <header className="shrink-0 border-b border-line bg-bg/90 safe-top backdrop-blur">
        <div className="flex items-center gap-1 px-1 py-1.5 lg:gap-2 lg:px-4">
          <Link
            to="/play"
            aria-label={t('game.backToGames')}
            className="inline-flex size-10 shrink-0 items-center justify-center rounded-md text-fg-muted hover:bg-surface-2 hover:text-fg"
          >
            <ArrowLeft className="size-5" />
          </Link>
          {g && (
            <div className="min-w-0 flex-1 truncate px-1 text-sm text-fg-muted lg:invisible">
              {t('game.bag', { count: g.bagCount })}
              {g.mode !== 'classic' && ` · ${t(`newGame.modes.${g.mode}.name`)}`}
            </div>
          )}
          {g?.state === 'in_progress' && (
            <EmoteButton
              gameId={g.id}
              onSent={(emote) => emotes.show(g.myPlayerId, emote)}
              className="size-10 shrink-0"
            />
          )}
          {g && g.state !== 'waiting_for_players' && (
            <span className="inline-flex lg:hidden">
              <IconButton label={t('game.more')} onClick={() => setMoreOpen(true)}>
                <MoreHorizontal className="size-5" />
              </IconButton>
            </span>
          )}
        </div>
        {/* On large screens the side panel shows the players instead. */}
        {g && (
          <div className="lg:hidden">
            <Scoreboard game={g} emotes={emotes.shown} />
          </div>
        )}
      </header>
      {content}
    </div>
  )
}
