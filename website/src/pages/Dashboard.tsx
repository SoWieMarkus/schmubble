import { ArrowLeft, ChevronDown, ChevronRight, History, Plus } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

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
    <section className="mb-5 sm:mb-8 max-sm:[&>h2]:mb-0">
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

/** The finished games on their own page, how phones open them. */
export function Archive() {
  const { t } = useTranslation()
  const finished = useGames('finished')
  return (
    <>
      <Link
        to="/play"
        className="mb-3 inline-flex items-center gap-1.5 text-sm font-medium text-fg-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" />
        {t('dashboard.title')}
      </Link>
      <PageTitle>{t('dashboard.archive')}</PageTitle>
      {finished.isPending ? (
        <Spinner className="mx-auto" />
      ) : finished.data?.length ? (
        finished.data.map((g) => <GameCard key={g.id} game={g} />)
      ) : (
        <EmptyState title={t('dashboard.archiveEmpty')} />
      )}
    </>
  )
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
      {/* On phones the daily challenge comes first, like in the app. */}
      <div className="flex flex-col">
        <div className="max-sm:order-last">
          <PageTitle
            compact
            action={
              <Button
                className="max-sm:h-8 max-sm:gap-1.5 max-sm:px-3 max-sm:text-sm"
                onClick={() => setCreating(true)}
              >
                <Plus className="size-4" />
                {t('dashboard.newGame')}
              </Button>
            }
          >
            {t('dashboard.title')}
          </PageTitle>
        </div>
        {daily.data && <DailyTeaser streak={daily.data.streak} today={daily.data.challenges} />}
      </div>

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

      <Link to="/play/archive" className="flex min-h-14 items-center gap-3 py-2 sm:hidden">
        <History className="size-5 shrink-0 text-fg-muted" />
        <span className="min-w-0 flex-1">
          <span className="block font-medium">{t('dashboard.archive')}</span>
          <span className="block text-sm text-fg-muted">{t('dashboard.archiveHint')}</span>
        </span>
        <ChevronRight className="size-5 shrink-0 text-fg-subtle" />
      </Link>
      <div className="mt-4 flex justify-center max-sm:hidden">
        <Button variant="ghost" onClick={() => setShowFinished((s) => !s)}>
          {showFinished ? t('dashboard.hideFinished') : t('dashboard.showFinished')}
          <ChevronDown
            className={`size-4 transition-transform ${showFinished ? 'rotate-180' : ''}`}
          />
        </Button>
      </div>
      {showFinished && (
        <div className="mt-4 max-sm:hidden">
          <FinishedGames />
        </div>
      )}

      <NewGameDialog open={creating} onOpenChange={setCreating} />
    </>
  )
}
