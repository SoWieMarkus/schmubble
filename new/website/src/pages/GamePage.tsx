import { ArrowLeft } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { Link, useParams } from 'react-router'

import { ApiError } from '@/api/client'
import { useGame, useGameAction } from '@/api/hooks'
import { PlayerAvatar } from '@/components/GameCard'
import { TileBack } from '@/components/Tile'
import { Badge, Button, Card, EmptyState, FullPageSpinner } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { playerName } from '@/lib/games'
import { showError } from '@/lib/toast'
import { flagUrl } from '@/lib/urls'

/**
 * Placeholder of the game page: players, scores and the invitation actions.
 * The interactive board follows in the next phase.
 */
export default function GamePage() {
  const { t } = useTranslation()
  const { id } = useParams()
  const gameId = Number(id)
  const game = useGame(gameId)
  const accept = useGameAction('accept')
  const decline = useGameAction('decline')
  const cancel = useGameAction('cancel')

  if (game.isPending) return <FullPageSpinner />
  if (game.isError) {
    const code = game.error instanceof ApiError ? game.error.code : undefined
    return (
      <EmptyState
        title={code === 'not_a_player' ? t('errors.not_a_player') : errorMessage(game.error)}
      />
    )
  }

  const g = game.data
  const me = g.players.find((p) => p.id === g.myPlayerId)
  const invited = g.state === 'waiting_for_players' && me?.inviteStatus === 'pending'
  const isCreator = g.creatorPlayerId === g.myPlayerId

  return (
    <div className="mx-auto max-w-2xl">
      <Link
        to="/play"
        className="mb-4 inline-flex items-center gap-1 text-sm text-fg-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" />
        {t('common.back')}
      </Link>
      <div className="mb-6 flex items-center gap-3">
        <img
          src={flagUrl(g.language)}
          alt={g.language}
          className="h-4 w-6 rounded-[2px] object-cover"
        />
        <Badge tone={g.state === 'in_progress' ? 'primary' : 'neutral'}>
          {t(`game.state.${g.state}`)}
        </Badge>
        {g.state === 'in_progress' && (
          <span className="text-sm text-fg-muted">{t('game.bag', { count: g.bagCount })}</span>
        )}
      </div>

      <Card className="mb-4">
        <ul className="flex flex-col divide-y divide-line">
          {g.players.map((p) => (
            <li
              key={p.id}
              className={cn('flex items-center gap-3 py-3', !p.active && 'opacity-50')}
            >
              <PlayerAvatar player={p} />
              <div className="min-w-0 flex-1">
                <div className="truncate font-medium">
                  {playerName(p, t)}
                  {p.id === g.myPlayerId && (
                    <span className="text-fg-subtle"> ({t('common.you')})</span>
                  )}
                </div>
                <div className="flex items-center gap-2 text-sm text-fg-muted">
                  {g.state === 'waiting_for_players' ? (
                    t(`game.invite.${p.inviteStatus}`)
                  ) : (
                    <span className="flex text-[12px]">
                      {Array.from({ length: p.rackCount }, (_, i) => (
                        <TileBack key={i} className="-ml-0.5 first:ml-0" />
                      ))}
                    </span>
                  )}
                </div>
              </div>
              {g.currentPlayerId === p.id && <Badge tone="primary">{t('game.onTurn')}</Badge>}
              {g.state !== 'waiting_for_players' && (
                <span className="font-serif text-xl font-semibold tabular">{p.score}</span>
              )}
            </li>
          ))}
        </ul>
      </Card>

      {invited && (
        <div className="mb-4 flex gap-2">
          <Button
            variant="secondary"
            loading={decline.isPending}
            onClick={() => decline.mutate(gameId, { onError: showError })}
          >
            {t('dashboard.decline')}
          </Button>
          <Button
            loading={accept.isPending}
            onClick={() => accept.mutate(gameId, { onError: showError })}
          >
            {t('dashboard.accept')}
          </Button>
        </div>
      )}
      {g.state === 'waiting_for_players' && isCreator && (
        <Button
          variant="danger"
          loading={cancel.isPending}
          onClick={() => cancel.mutate(gameId, { onError: showError })}
        >
          {t('game.cancelGame')}
        </Button>
      )}

      <p className="mt-8 text-center text-sm text-fg-subtle">{t('game.comingSoon')}</p>
    </div>
  )
}
