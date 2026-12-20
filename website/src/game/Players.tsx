import { useTranslation } from 'react-i18next'

import type { Game, Move, Player } from '@/api/types'
import { PlayerAvatar } from '@/components/GameCard'
import { TileBack } from '@/components/Tile'
import { cn } from '@/lib/cn'
import { relativeTime } from '@/lib/format'
import { playerName, showsPresence } from '@/lib/games'

import { WithEmote } from './Emotes'
import { noEmotes, type ShownEmotes } from './useEmotes'

/** Compact score strip for the top of the game page. */
export function PlayerStrip({ game, emotes = noEmotes }: { game: Game; emotes?: ShownEmotes }) {
  const { t } = useTranslation()
  const players = game.players.filter((p) => p.inviteStatus !== 'declined')
  return (
    <ul className="flex min-w-0 flex-1 items-stretch gap-1.5 overflow-x-auto">
      {players.map((p) => {
        const onTurn = p.id === game.currentPlayerId
        return (
          <li
            key={p.id}
            className={cn(
              'flex min-w-0 flex-1 items-center gap-2 rounded-lg border px-2 py-1.5 transition-colors',
              onTurn ? 'border-primary-ink bg-primary-soft/60' : 'border-transparent',
              !p.active && 'opacity-45',
            )}
          >
            <WithEmote emote={emotes[p.id]} size="sm">
              <PlayerAvatar
                player={p}
                language={game.language}
                size="sm"
                presence={showsPresence(game, p)}
              />
            </WithEmote>
            <div className="min-w-0">
              <div className="hidden truncate text-xs font-medium text-fg-muted sm:block">
                {p.id === game.myPlayerId
                  ? t('common.you')
                  : p.bot
                    ? (p.botName ?? t(`bots.level.${p.bot}`))
                    : playerName(p, t)}
              </div>
              <div className="font-display text-xl leading-none font-semibold tabular sm:text-lg">
                {p.score}
              </div>
            </div>
          </li>
        )
      })}
    </ul>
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
