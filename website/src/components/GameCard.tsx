import { Check, Hourglass } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useGameAction } from '@/api/hooks'
import type { GameSummary, Player } from '@/api/types'
import { cn } from '@/lib/cn'
import { relativeTime } from '@/lib/format'
import {
  forfeitWarning,
  groupOf,
  outcomeOf,
  playerName,
  seatedPlayers,
  timeLeft,
} from '@/lib/games'
import { showError } from '@/lib/toast'
import { flagUrl } from '@/lib/urls'

import { BotAvatar, UserAvatar } from './Avatar'
import { Badge, Button } from './ui'

export function PlayerAvatar({
  player,
  language,
  size = 'md',
  presence = false,
}: {
  player: Player
  /** Language of the game: a bot shows its persona for it. */
  language?: string
  size?: 'xs' | 'sm' | 'md' | 'lg'
  /** Show the online dot of humans and the badge of bots. */
  presence?: boolean
}) {
  if (player.bot)
    return (
      <BotAvatar
        level={player.bot}
        botId={player.botId}
        language={language}
        size={size}
        badge={presence}
      />
    )
  return <UserAvatar user={player.user} size={size} online={presence ? player.online : undefined} />
}

/** On phones a status is a plain line of text, like in the app. */
const plainOnPhones =
  'max-sm:h-auto max-sm:bg-transparent max-sm:px-0 max-sm:text-sm max-sm:font-normal'

function Status({ game }: { game: GameSummary }) {
  const { t } = useTranslation()
  const group = groupOf(game)
  const current = game.players.find((p) => p.id === game.currentPlayerId)
  const creator = game.players.find((p) => p.id === game.creatorPlayerId)
  const warning = forfeitWarning(game)
  if (warning !== null) {
    const left = timeLeft(warning, t)
    return (
      <span className="text-sm text-danger">
        {group === 'yourTurn'
          ? t('game.forfeitSoonYou', { left })
          : t('game.forfeitSoon', { name: current ? playerName(current, t) : '?', left })}
      </span>
    )
  }
  switch (group) {
    case 'yourTurn':
      return (
        <Badge tone="primary" className={cn(plainOnPhones, 'max-sm:text-primary-ink')}>
          {t('dashboard.yourTurn')}
        </Badge>
      )
    case 'theirTurn':
      return (
        <span className="text-sm text-fg-muted">
          {t('dashboard.turnOf', { name: current ? playerName(current, t) : '?' })}
        </span>
      )
    case 'waiting':
      return (
        <span className="text-sm text-fg-muted">
          {t('dashboard.waitingFor', {
            count: game.players.filter((p) => p.inviteStatus === 'pending').length,
          })}
        </span>
      )
    case 'invitation':
      return (
        <span className="text-sm text-fg-muted max-sm:text-primary-ink">
          {t('dashboard.invitedBy', { name: creator ? playerName(creator, t) : '?' })}
        </span>
      )
    case 'finished': {
      const outcome = outcomeOf(game)
      if (!outcome) return null
      return (
        <Badge
          tone={outcome === 'won' ? 'primary' : 'neutral'}
          className={cn(plainOnPhones, outcome === 'won' && 'max-sm:text-primary-ink')}
        >
          {t(`dashboard.${outcome}`)}
        </Badge>
      )
    }
  }
  return null
}

function InvitationActions({ game }: { game: GameSummary }) {
  const { t } = useTranslation()
  const accept = useGameAction('accept')
  const decline = useGameAction('decline')
  return (
    <div className="flex gap-2 max-sm:flex-row-reverse max-sm:justify-end">
      <Button
        size="sm"
        variant="secondary"
        className="max-sm:border-transparent max-sm:bg-transparent max-sm:text-fg-muted"
        loading={decline.isPending}
        onClick={() => decline.mutate(game.id, { onError: showError })}
      >
        {t('dashboard.decline')}
      </Button>
      <Button
        size="sm"
        loading={accept.isPending}
        onClick={() => accept.mutate(game.id, { onError: showError })}
      >
        <Check className="size-4 sm:hidden" />
        {t('dashboard.accept')}
      </Button>
    </div>
  )
}

/** One game in the dashboard lists. */
export function GameCard({ game }: { game: GameSummary }) {
  const { t } = useTranslation()
  const group = groupOf(game)
  const players = seatedPlayers(game)
  const opponents = players.filter((p) => p.id !== game.myPlayerId)
  const me = players.find((p) => p.id === game.myPlayerId)
  const showScores = game.state === 'in_progress' || game.state === 'completed'
  const best = Math.max(0, ...opponents.map((p) => p.score))

  return (
    <div className="relative -mx-2 flex flex-wrap items-center gap-3 rounded-md px-2 py-3.5 transition-colors hover:bg-surface-2 sm:flex-nowrap sm:py-3">
      <div className="flex min-w-0 flex-1 items-center gap-3">
        <div className="flex -space-x-3">
          {opponents.slice(0, 3).map((p) => (
            <PlayerAvatar key={p.id} player={p} language={game.language} />
          ))}
        </div>
        <div className="min-w-0">
          <Link
            to={`/games/${game.id}`}
            className="flex items-center gap-1.5 font-medium after:absolute after:inset-0 after:content-[''] max-sm:font-semibold"
          >
            <span className="truncate">
              <span className="text-fg-subtle max-sm:hidden">{t('dashboard.vs')} </span>
              {opponents.map((p) => playerName(p, t)).join(', ')}
            </span>
            {forfeitWarning(game) !== null && (
              <Hourglass className="size-4 shrink-0 text-danger" aria-hidden />
            )}
          </Link>
          <div className="mt-0.5 flex flex-wrap items-center gap-x-2 gap-y-1">
            <Status game={game} />
            {game.mode !== 'classic' && (
              <span className="text-sm text-fg-muted">
                · {t(`newGame.modes.${game.mode}.name`)}
              </span>
            )}
            <span className="text-xs text-fg-subtle max-sm:hidden">
              · {t('dashboard.updated', { time: relativeTime(game.updatedAt) })}
            </span>
          </div>
        </div>
      </div>

      <div className="flex shrink-0 flex-col-reverse items-end gap-1 sm:flex-row sm:items-center sm:gap-4">
        <img
          src={flagUrl(game.language)}
          alt={game.language}
          className="h-3.5 w-5 rounded-[2px] object-cover"
        />
        {showScores && me && (
          <div className="font-display text-lg font-semibold tabular">
            <span className={cn(me.score >= best ? 'text-primary-ink' : 'text-fg')}>
              {me.score}
            </span>
            <span className="mx-1 text-fg-subtle">:</span>
            <span className="text-fg-muted">{best}</span>
          </div>
        )}
      </div>
      {group === 'invitation' && (
        <div className="relative z-10 max-sm:w-full sm:ml-1">
          <InvitationActions game={game} />
        </div>
      )}
    </div>
  )
}
