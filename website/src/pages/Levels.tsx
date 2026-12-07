import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useLanguages, useLevels } from '@/api/hooks'
import type { LevelSummary } from '@/api/types'
import { LanguageTabs } from '@/components/Daily'
import { XPBar } from '@/components/LevelBadge'
import { MedalBadge } from '@/components/Medal'
import { EmptyState, PageTitle, Spinner } from '@/components/ui'
import { cn } from '@/lib/cn'
import { useLevelLanguage, useLevelSort } from '@/lib/levels'
import { type LevelSort, levelSorts, medalProgress, rank, sortLevels } from '@/lib/medals'

function LevelTile({ level }: { level: LevelSummary }) {
  const { t } = useTranslation()
  const played = level.best !== undefined
  return (
    <Link
      to={`/levels/${level.language}/${level.number}`}
      aria-label={t('levels.levelLabel', {
        number: level.number,
        medal: t(`levels.medals.${level.medal}`),
      })}
      className={cn(
        'flex aspect-square flex-col items-center justify-center gap-1 rounded-lg border bg-surface transition-colors hover:border-line-strong hover:bg-surface-2',
        level.medal === 'champion' ? 'border-medal-champion/60' : 'border-line',
      )}
    >
      <span className="font-display text-2xl font-semibold tabular">{level.number}</span>
      <MedalBadge medal={level.medal} label={false} />
      <span className="h-4 text-xs text-fg-muted tabular">
        {played ? t('game.points', { count: level.best?.score ?? 0 }) : ''}
      </span>
    </Link>
  )
}

/** How far the medals of all levels are, as a bar with percent. */
function Progress({ levels }: { levels: LevelSummary[] }) {
  const { t } = useTranslation()
  const played = levels.filter((l) => l.best !== undefined).length
  const share = medalProgress(levels)
  return (
    <div className="mb-6 max-w-xl text-sm text-fg-muted">
      <div className="mb-1.5 flex items-baseline justify-between gap-4">
        <span>{t('levels.played', { count: played, total: levels.length })}</span>
        <span className="font-medium text-fg tabular">
          {t('levels.progress', { percent: Math.floor(share * 100) })}
        </span>
      </div>
      <XPBar share={share} />
    </div>
  )
}

/** Buttons to pick the order of the level list. */
function SortTabs({ value, onChange }: { value: LevelSort; onChange: (sort: LevelSort) => void }) {
  const { t } = useTranslation()
  return (
    <div
      className="inline-flex rounded-md border border-line bg-surface p-0.5 text-sm"
      role="radiogroup"
      aria-label={t('levels.sort.label')}
    >
      {levelSorts.map((sort) => (
        <button
          key={sort}
          type="button"
          role="radio"
          aria-checked={value === sort}
          onClick={() => onChange(sort)}
          className={cn(
            'h-8 cursor-pointer rounded px-3 font-medium transition-colors',
            value === sort ? 'bg-surface-2 text-fg' : 'text-fg-muted hover:text-fg',
          )}
        >
          {t(`levels.sort.${sort}`)}
        </button>
      ))}
    </div>
  )
}

export default function Levels() {
  const { t } = useTranslation()
  const languages = useLanguages()
  const codes = languages.data?.map((l) => l.code) ?? []
  const [language, setLanguage] = useLevelLanguage(codes)
  const levels = useLevels(language)
  const [sort, setSort] = useLevelSort()
  // The next level to try: the first without gold or better.
  const next = levels.data?.find((l) => rank(l.medal) < rank('gold'))

  return (
    <>
      <PageTitle action={<LanguageTabs codes={codes} value={language} onChange={setLanguage} />}>
        {t('levels.title')}
      </PageTitle>

      {levels.isPending ? (
        <div className="flex justify-center py-16">
          <Spinner />
        </div>
      ) : levels.isError || levels.data.length === 0 ? (
        <EmptyState title={t('levels.empty')} />
      ) : (
        <>
          <Progress levels={levels.data} />
          <div className="mb-6 flex flex-wrap items-center justify-between gap-3">
            {next ? (
              <Link
                to={`/levels/${next.language}/${next.number}`}
                className="inline-flex h-11 items-center rounded-md bg-primary px-5 font-medium text-on-primary hover:bg-primary-hover"
              >
                {next.best
                  ? t('levels.continue', { number: next.number })
                  : t('levels.start', { number: next.number })}
              </Link>
            ) : (
              <span />
            )}
            <SortTabs value={sort} onChange={setSort} />
          </div>
          <div className="grid grid-cols-4 gap-2 sm:grid-cols-6 lg:grid-cols-8">
            {sortLevels(levels.data, sort).map((l) => (
              <LevelTile key={l.number} level={l} />
            ))}
          </div>
        </>
      )}
    </>
  )
}
