import { useTranslation } from 'react-i18next'

import { useGameAction } from '@/api/hooks'
import type { Game } from '@/api/types'
import { PlayerAvatar } from '@/components/GameCard'
import { Badge, Button, Card } from '@/components/ui'
import { playerName } from '@/lib/games'
import { showError } from '@/lib/toast'
import { flagUrl } from '@/lib/urls'

import { AssistBadges } from './MoveRating'

/** A game that waits for answers to its invitations. */
export function WaitingRoom({ game }: { game: Game }) {
  const { t } = useTranslation()
  const accept = useGameAction('accept')
  const decline = useGameAction('decline')
  const cancel = useGameAction('cancel')
  const me = game.players.find((p) => p.id === game.myPlayerId)
  const invited = me?.inviteStatus === 'pending'

  return (
    <div className="mx-auto w-full max-w-xl px-4 py-6">
      <div className="mb-4 flex items-center gap-3 max-lg:hidden">
        <img
          src={flagUrl(game.language)}
          alt={game.language}
          className="h-4 w-6 rounded-[2px] object-cover"
        />
        <Badge>{t('game.state.waiting_for_players')}</Badge>
      </div>
      <div className="mb-3 lg:hidden">
        <h2 className="font-display text-lg font-semibold">
          {t('game.state.waiting_for_players')}
        </h2>
        <p className="text-sm text-fg-muted">{t('game.waitingHint')}</p>
      </div>
      <AssistBadges game={game} className="mb-4" />
      <Card className="mb-4">
        <ul className="flex flex-col divide-y divide-line">
          {game.players.map((p) => (
            <li key={p.id} className="flex items-center gap-3 py-3">
              <PlayerAvatar player={p} language={game.language} />
              <span className="flex-1 font-medium">
                {playerName(p, t)}
                {p.id === game.myPlayerId && (
                  <span className="text-fg-subtle"> ({t('common.you')})</span>
                )}
              </span>
              <Badge
                tone={
                  p.inviteStatus === 'accepted'
                    ? 'primary'
                    : p.inviteStatus === 'declined'
                      ? 'danger'
                      : 'neutral'
                }
              >
                {t(`game.invite.${p.inviteStatus}`)}
              </Badge>
            </li>
          ))}
        </ul>
      </Card>
      {invited && (
        <div className="flex gap-2">
          <Button
            variant="secondary"
            loading={decline.isPending}
            onClick={() => decline.mutate(game.id, { onError: showError })}
          >
            {t('dashboard.decline')}
          </Button>
          <Button
            loading={accept.isPending}
            onClick={() => accept.mutate(game.id, { onError: showError })}
          >
            {t('dashboard.accept')}
          </Button>
        </div>
      )}
      {game.creatorPlayerId === game.myPlayerId && (
        <Button
          variant="danger"
          loading={cancel.isPending}
          onClick={() => cancel.mutate(game.id, { onError: showError })}
        >
          {t('game.cancelGame')}
        </Button>
      )}
    </div>
  )
}
