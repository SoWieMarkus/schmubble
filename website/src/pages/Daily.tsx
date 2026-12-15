import { ArrowLeft } from 'lucide-react'
import { useEffect, useRef } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useSearchParams } from 'react-router'
import { toast } from 'sonner'

import { useDaily } from '@/api/hooks'
import type { DailyEvent, DailyOverview } from '@/api/types'
import {
  DailyInfo,
  EventBanner,
  LanguageTabs,
  StreakPanel,
  TodayRow,
  YesterdayRow,
} from '@/components/Daily'
import { DailyCalendar } from '@/components/DailyCalendar'
import { EmptyState, PageTitle, SectionTitle, Spinner } from '@/components/ui'
import { currentLocale, errorMessage } from '@/i18n'
import { isMonth, useCountdown } from '@/lib/daily'
import { useStoredLanguage } from '@/lib/levels'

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
  return <Overview overview={d} countdown={countdown} />
}

function Overview({ overview: d, countdown }: { overview: DailyOverview; countdown: string }) {
  const { t } = useTranslation()
  const codes = d.challenges.map((c) => c.language)
  const playedToday = d.challenges.find((c) => c.best)?.language
  const [language, setLanguage] = useStoredLanguage('daily:language', codes, playedToday)
  // In the URL, so going back from a challenge returns to its month.
  const [params, setParams] = useSearchParams()
  const thisMonth = d.today.slice(0, 7)
  const picked = params.get('month')
  const month = isMonth(picked) && picked < thisMonth ? picked : thisMonth
  const today = d.challenges.find((c) => c.language === language)
  const yesterday = d.yesterday.find((c) => c.language === language && c.available)
  return (
    <>
      <Link
        to="/play"
        className="-mt-2 mb-2 inline-flex items-center gap-1.5 text-sm font-medium text-fg-muted hover:text-fg"
      >
        <ArrowLeft className="size-4" />
        {t('game.backToGames')}
      </Link>
      <PageTitle action={<DailyInfo />}>{t('daily.title')}</PageTitle>

      <StreakPanel streak={d.streak} />
      {d.events.map((e) => (
        <EventBanner key={e.id} event={e} />
      ))}

      <div className="mt-7 mb-3">
        <LanguageTabs codes={codes} value={language} onChange={setLanguage} />
      </div>

      <section>
        <div className="flex items-baseline justify-between gap-3">
          <SectionTitle>{t('daily.today')}</SectionTitle>
          <span className="text-xs text-fg-subtle tabular">
            {t('daily.nextShort', { time: countdown })}
          </span>
        </div>
        <div className="-mt-2">
          <TodayRow card={today} />
        </div>
      </section>

      {yesterday && (
        <section className="mt-4 border-t border-line pt-4">
          <SectionTitle>{t('daily.yesterday')}</SectionTitle>
          <div className="-mt-2">
            <YesterdayRow card={yesterday} />
          </div>
        </section>
      )}

      <div className="mt-4 border-t border-line pt-4">
        <DailyCalendar
          language={language}
          today={d.today}
          month={month}
          onMonth={(m) =>
            setParams(m === thisMonth ? {} : { month: m }, {
              replace: true,
              preventScrollReset: true,
            })
          }
        />
      </div>
    </>
  )
}
