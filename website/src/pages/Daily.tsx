import { ArrowLeft } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'

import { useDaily } from '@/api/hooks'
import type { DailyEvent } from '@/api/types'
import { ChallengeCard, EventBanner, StreakPanel } from '@/components/Daily'
import { EmptyState, PageTitle, SectionTitle, Spinner } from '@/components/ui'
import { currentLocale, errorMessage } from '@/i18n'
import { useCountdown } from '@/lib/daily'

/** Celebrates skins awarded by this load of the overview, once each. */
function useAwardToasts(events: DailyEvent[] | undefined) {
  const { t } = useTranslation()
  const shown = useRef(new Set<string>())
  useEffect(() => {
    for (const e of events ?? []) {
      if (!e.justAwarded || shown.current.has(e.id)) continue
      shown.current.add(e.id)
      toast.success(
        t('daily.event.awardedToast', { name: currentLocale() === 'de' ? e.name.de : e.name.en }),
      )
    }
  }, [events, t])
}

export default function Daily() {
  const { t } = useTranslation()
  const daily = useDaily()
  const countdown = useCountdown(daily.data?.nextAt)
  useAwardToasts(daily.data?.events)

  if (daily.isPending) {
    return (
      <div className="flex justify-center py-16">
        <Spinner />
      </div>
    )
  }
  if (daily.isError) return <EmptyState title={errorMessage(daily.error)} />

  const d = daily.data
  const yesterday = d.yesterday.filter((c) => c.available)
  return (
    <>
      <Link
        to="/play"
        className="-mt-2 mb-2 inline-flex items-center gap-1.5 text-sm font-medium text-fg-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" />
        {t('game.backToGames')}
      </Link>
      <PageTitle>{t('daily.title')}</PageTitle>
      <p className="-mt-3 mb-4 max-w-xl text-fg-muted">{t('daily.intro')}</p>

      <StreakPanel streak={d.streak} />
      {d.events.map((e) => (
        <EventBanner key={e.id} event={e} />
      ))}

      <section className="mt-6 mb-8">
        <SectionTitle>{t('daily.today')}</SectionTitle>
        <div className="grid gap-3 sm:grid-cols-2">
          {d.challenges.map((c) => (
            <ChallengeCard key={c.language} card={c} revealed={false} />
          ))}
        </div>
        <p className="mt-2 text-sm text-fg-subtle tabular">
          {t('daily.nextIn', { time: countdown })}
        </p>
      </section>

      {yesterday.length > 0 && (
        <section className="mb-8">
          <SectionTitle>{t('daily.yesterday')}</SectionTitle>
          <div className="grid gap-3 sm:grid-cols-2">
            {yesterday.map((c) => (
              <ChallengeCard key={c.language} card={c} revealed />
            ))}
          </div>
        </section>
      )}
    </>
  )
}
