import { ArrowDownUp, Check } from 'lucide-react'
import { DropdownMenu } from 'radix-ui'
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

/** Icon button with a menu to pick the order of the level list. */
function SortMenu({ value, onChange }: { value: LevelSort; onChange: (sort: LevelSort) => void }) {
  const { t } = useTranslation()
  return (
    <DropdownMenu.Root>
      <DropdownMenu.Trigger
        className={cn(
          'inline-flex size-9 shrink-0 cursor-pointer items-center justify-center rounded-md border transition-colors hover:bg-surface-2 hover:text-fg',
          // Shows when the list is in another order than by number.
          value === 'number' ? 'border-line text-fg-muted' : 'border-primary/60 text-primary-ink',
        )}
        aria-label={t('levels.sort.label')}
        title={t('levels.sort.label')}
      >
        <ArrowDownUp className="size-4" />
      </DropdownMenu.Trigger>
      <DropdownMenu.Portal>
        <DropdownMenu.Content
          align="end"
          sideOffset={8}
          className="z-50 min-w-44 rounded-lg border border-line bg-surface p-1 shadow-overlay"
        >
          <DropdownMenu.Label className="px-3 py-1.5 text-xs font-medium text-fg-muted">
            {t('levels.sort.label')}
          </DropdownMenu.Label>
          <DropdownMenu.RadioGroup
            value={value}
            onValueChange={(v) => {
              const sort = levelSorts.find((s) => s === v)
              if (sort) onChange(sort)
            }}
          >
            {levelSorts.map((sort) => (
              <DropdownMenu.RadioItem
                key={sort}
                value={sort}
                className="relative flex cursor-pointer items-center gap-2 rounded-md py-2 pr-3 pl-8 text-sm outline-none data-highlighted:bg-surface-2"
              >
                <DropdownMenu.ItemIndicator className="absolute left-2.5 inline-flex">
                  <Check className="size-4" />
                </DropdownMenu.ItemIndicator>
                {t(`levels.sort.${sort}`)}
              </DropdownMenu.RadioItem>
            ))}
          </DropdownMenu.RadioGroup>
        </DropdownMenu.Content>
      </DropdownMenu.Portal>
    </DropdownMenu.Root>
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
      <PageTitle
        action={
          <div className="flex items-center gap-2">
            <LanguageTabs codes={codes} value={language} onChange={setLanguage} />
            {levels.data && levels.data.length > 0 && <SortMenu value={sort} onChange={setSort} />}
          </div>
        }
      >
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
          {next && (
            <Link
              to={`/levels/${next.language}/${next.number}`}
              className="mb-6 inline-flex h-11 items-center rounded-md bg-primary px-5 font-medium text-on-primary hover:bg-primary-hover"
            >
              {next.best
                ? t('levels.continue', { number: next.number })
                : t('levels.start', { number: next.number })}
            </Link>
          )}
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
