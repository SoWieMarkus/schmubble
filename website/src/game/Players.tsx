import { useTranslation } from 'react-i18next'

import type { Game, Move, Player } from '@/api/types'
import { PlayerAvatar } from '@/components/GameCard'
import { TileBack } from '@/components/Tile'
import { cn } from '@/lib/cn'
import { relativeTime } from '@/lib/format'
import { playerName, showsPresence } from '@/lib/games'

import { WithEmote } from './Emotes'
import { noEmotes, type ShownEmotes } from './useEmotes'

/**
 * The players at the top of the game page on small screens, like the
 * scoreboard of the app: everyone in a column of the same width with avatar
 * and score, the name and the tiles on the rack. A bar below the player on
 * turn slides over when the turn changes.
 */
export function Scoreboard({
  game,
  emotes = noEmotes,
}: {
  game: Pick<Game, 'players' | 'myPlayerId' | 'currentPlayerId' | 'state' | 'language'>
  emotes?: ShownEmotes
}) {
  const { t } = useTranslation()
  const players = game.players.filter((p) => p.inviteStatus !== 'declined')
  const turn = players.findIndex((p) => p.id === game.currentPlayerId)
  const column = 100 / Math.max(1, players.length)
  return (
    <div className="px-2 pt-0.5 pb-2">
      <ul className="flex">
        {players.map((p) => {
          const onTurn = p.id === game.currentPlayerId
          return (
            <li
              key={p.id}
              aria-current={onTurn || undefined}
              className={cn(
                'flex min-w-0 flex-1 flex-col items-center gap-[3px] px-0.5',
                !p.active && 'opacity-45',
              )}
            >
              <div className="flex items-center gap-1.5">
                <WithEmote emote={emotes[p.id]} size="sm">
                  <PlayerAvatar
                    player={p}
                    language={game.language}
                    size="xs"
                    presence={showsPresence(game, p)}
                  />
                </WithEmote>
                <span
                  className={cn(
                    'font-display text-[17px] leading-5 font-bold tabular',
                    onTurn ? 'text-primary-ink' : 'text-fg',
                  )}
                >
                  {p.score}
                </span>
              </div>
              <div
                className={cn(
                  'max-w-full truncate text-xs',
                  onTurn ? 'font-semibold text-primary-ink' : 'text-fg-muted',
                  p.id === game.myPlayerId && 'first-letter:uppercase',
                )}
              >
                {p.id === game.myPlayerId ? t('common.you') : playerName(p, t)}
              </div>
              {/* Short screens keep the room for the board. */}
              <div className="flex h-2.5 items-center gap-px text-[8px] [@media(max-height:620px)]:hidden">
                {Array.from({ length: p.rackCount }, (_, i) => (
                  <TileBack key={i} skin={p.skin} />
                ))}
              </div>
            </li>
          )
        })}
      </ul>
      <div className="relative mt-1.5 h-[3px]" aria-hidden>
        <span
          className={cn(
            'absolute inset-y-0 rounded-full bg-primary-ink transition-[left,opacity] duration-300 motion-reduce:transition-none',
            turn < 0 && 'opacity-0',
          )}
          style={{ width: `${column * 0.6}%`, left: `${column * (Math.max(0, turn) + 0.2)}%` }}
        />
      </div>
    </div>
  )
}

/** Detailed player list with tile backs, for the side panel. */
export function PlayerList({
  game,
  emotes = noEmotes,
}: {
  game: Pick<Game, 'players' | 'myPlayerId' | 'currentPlayerId' | 'state'> & { language?: string }
  emotes?: ShownEmotes
}) {
  const { t } = useTranslation()
  return (
    <ul className="flex flex-col gap-1">
      {game.players
        .filter((p) => p.inviteStatus !== 'declined')
        .map((p) => (
          <li
            key={p.id}
            className={cn(
              'flex items-center gap-3 rounded-lg px-2 py-2',
              p.id === game.currentPlayerId && 'bg-primary-soft/60',
              !p.active && 'opacity-45',
            )}
          >
            <WithEmote emote={emotes[p.id]}>
              <PlayerAvatar player={p} language={game.language} presence={showsPresence(game, p)} />
            </WithEmote>
            <div className="min-w-0 flex-1">
              <div className="truncate font-medium">
                {playerName(p, t)}
                {p.id === game.myPlayerId && (
                  <span className="text-fg-subtle"> ({t('common.you')})</span>
                )}
              </div>
              <div className="flex text-[13px]" aria-label={String(p.rackCount)}>
                {Array.from({ length: p.rackCount }, (_, i) => (
                  <TileBack key={`${p.id}-${i}`} skin={p.skin} className="-ml-px first:ml-0" />
                ))}
              </div>
            </div>
            <div className="text-right">
              <div className="font-display text-2xl leading-none font-semibold tabular">
                {p.score}
              </div>
              {p.finalAdjustment !== 0 && (
                <div className="text-xs text-fg-subtle tabular">
                  {p.finalAdjustment > 0 ? '+' : ''}
                  {p.finalAdjustment}
                </div>
              )}
            </div>
          </li>
        ))}
    </ul>
  )
}

function describeMove(m: Move, t: ReturnType<typeof useTranslation>['t']): string {
  switch (m.type) {
    case 'place':
      return t('game.moves.place', { words: m.words.map((w) => w.word).join(', ') })
    case 'exchange':
      return t('game.moves.exchange', { count: m.exchangedCount })
    case 'pass':
      return t('game.moves.pass')
    case 'forfeit':
      return t('game.moves.forfeit')
  }
  return ''
}

/** The moves of a game, newest first. */
export function History({
  moves,
  players,
  language,
}: {
  moves: Move[]
  players: Player[]
  /** Language of the game: bots show their persona for it. */
  language?: string
}) {
  const { t } = useTranslation()
  if (moves.length === 0)
    return <p className="py-6 text-center text-sm text-fg-subtle">{t('game.noMoves')}</p>
  return (
    <ol className="flex flex-col divide-y divide-line">
      {moves.toReversed().map((m) => {
        const p = players.find((x) => x.id === m.playerId)
        return (
          <li key={m.turnNumber} className="flex items-center gap-3 py-2.5">
            {p && <PlayerAvatar player={p} language={language} size="sm" />}
            <div className="min-w-0 flex-1">
              <div className="truncate text-sm">
                <span className="font-medium">{p ? playerName(p, t) : '?'}</span>{' '}
                {describeMove(m, t)}
              </div>
              <div className="text-xs text-fg-subtle">{relativeTime(m.createdAt)}</div>
            </div>
            {m.type === 'place' && (
              <span className="font-display text-lg font-semibold tabular">+{m.score}</span>
            )}
          </li>
        )
      })}
    </ol>
  )
}
