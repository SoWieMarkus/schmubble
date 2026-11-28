import { ChevronDown, Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'

import { useDaily, useGames } from '@/api/hooks'
import type { GameSummary } from '@/api/types'
import { DailyTeaser } from '@/components/Daily'
import { GameCard } from '@/components/GameCard'
import { NewGameDialog } from '@/components/NewGameDialog'
import { Button, EmptyState, PageTitle, SectionTitle, Spinner } from '@/components/ui'
import { type GameGroup, groupOf } from '@/lib/games'

const order: Exclude<GameGroup, 'finished'>[] = ['invitation', 'yourTurn', 'theirTurn', 'waiting']

const titles = {
  invitation: 'dashboard.invitations',
  yourTurn: 'dashboard.yourTurn',
  theirTurn: 'dashboard.theirTurn',
  waiting: 'dashboard.waiting',
} as const

function GameList({ title, games }: { title: string; games: GameSummary[] }) {
  if (games.length === 0) return null
  return (
    <section className="mb-8">
      <SectionTitle count={games.length}>{title}</SectionTitle>
      <div className="flex flex-col">
        {games.map((g) => (
          <GameCard key={g.id} game={g} />
        ))}
      </div>
    </section>
  )
}

function FinishedGames() {
  const { t } = useTranslation()
  const finished = useGames('finished')
  if (finished.isPending) return <Spinner className="mx-auto" />
  return <GameList title={t('dashboard.finished')} games={finished.data ?? []} />
}

export default function Dashboard() {
  const { t } = useTranslation()
  const active = useGames('active')
  const daily = useDaily()
  const [creating, setCreating] = useState(false)
  const [showFinished, setShowFinished] = useState(false)

  const groups = new Map<GameGroup, GameSummary[]>()
  for (const g of active.data ?? []) {
    const group = groupOf(g)
    groups.set(group, [...(groups.get(group) ?? []), g])
  }

  return (
    <>
      <PageTitle
        action={
          <Button onClick={() => setCreating(true)}>
            <Plus className="size-4" />
            {t('dashboard.newGame')}
          </Button>
        }
      >
        {t('dashboard.title')}
      </PageTitle>

      {daily.data && <DailyTeaser streak={daily.data.streak} today={daily.data.challenges} />}

      {active.isPending ? (
        <div className="flex justify-center py-16">
          <Spinner />
        </div>
      ) : active.data?.length === 0 ? (
        <EmptyState
          title={t('dashboard.empty')}
          action={
            <Button size="lg" onClick={() => setCreating(true)}>
              <Plus className="size-4" />
              {t('dashboard.newGame')}
            </Button>
          }
        >
          {t('dashboard.emptyHint')}
        </EmptyState>
      ) : (
        order.map((group) => (
          <GameList key={group} title={t(titles[group])} games={groups.get(group) ?? []} />
        ))
      )}

      <div className="mt-4 flex justify-center">
        <Button variant="ghost" onClick={() => setShowFinished((s) => !s)}>
          {showFinished ? t('dashboard.hideFinished') : t('dashboard.showFinished')}
          <ChevronDown
            className={`size-4 transition-transform ${showFinished ? 'rotate-180' : ''}`}
          />
        </Button>
      </div>
      {showFinished && (
        <div className="mt-4">
          <FinishedGames />
        </div>
      )}

      <NewGameDialog open={creating} onOpenChange={setCreating} />
    </>
  )
}
