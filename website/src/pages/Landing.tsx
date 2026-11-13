import { Bot, Clock, Sparkles } from 'lucide-react'
import { type ReactNode, Suspense, lazy, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'

import { useMe } from '@/api/hooks'
import { LanguageSwitch } from '@/components/LanguageSwitch'
import { Logo } from '@/components/Logo'
import { Tile, TileWord } from '@/components/Tile'
import { cn } from '@/lib/cn'
import { canAnimate3D } from '@/lib/webgl'

const TileHero = lazy(() => import('@/three/TileHero'))

const scores: Record<string, number> = {
  S: 1,
  C: 4,
  H: 2,
  M: 3,
  U: 1,
  B: 3,
  L: 2,
  E: 1,
  P: 4,
  I: 1,
  A: 1,
}

// A small corner of a board: SPIEL across, BLAU down through the L.
const size = 7
const cells: Record<string, string> = {
  '3,1': 'S',
  '3,2': 'P',
  '3,3': 'I',
  '3,4': 'E',
  '3,5': 'L',
  '2,5': 'B',
  '4,5': 'A',
  '5,5': 'U',
}
const premium: Record<string, string> = {
  '0,0': 'bg-cell-tw',
  '6,6': 'bg-cell-tw',
  '1,1': 'bg-cell-dw',
  '5,1': 'bg-cell-dl',
  '3,3': 'bg-cell-dw',
  '4,2': 'bg-cell-tl',
  '6,3': 'bg-cell-dl',
  '1,3': 'bg-cell-tl',
}

function BoardCorner() {
  return (
    <div
      className="grid gap-[3px] rounded-xl bg-board p-[6px] text-[34px] shadow-overlay sm:text-[44px]"
      style={{ gridTemplateColumns: `repeat(${size}, 1em)` }}
      aria-hidden
    >
      {Array.from({ length: size * size }, (_, i) => {
        const key = `${Math.floor(i / size)},${i % size}`
        const letter = cells[key]
        return (
          <span
            key={key}
            className={cn(
              'flex size-[1em] items-center justify-center rounded-[0.12em]',
              premium[key] ?? 'bg-cell',
            )}
          >
            {letter && (
              <Tile
                letter={letter}
                score={scores[letter]}
                className="animate-float"
                style={{ animationDelay: `${(i % 9) * 0.3}s`, animationDuration: '6s' }}
              />
            )}
          </span>
        )
      })}
    </div>
  )
}

function Feature({
  icon,
  title,
  children,
}: {
  icon: ReactNode
  title: string
  children: ReactNode
}) {
  return (
    <div className="rounded-xl border border-line bg-surface p-5">
      <div className="mb-3 inline-flex size-10 items-center justify-center rounded-lg bg-primary-soft text-on-primary-soft">
        {icon}
      </div>
      <h3 className="mb-1 font-serif text-lg font-semibold">{title}</h3>
      <p className="text-fg-muted">{children}</p>
    </div>
  )
}

/** The name in tiles: falling 3D tiles when possible, flat tiles otherwise. */
function Hero() {
  const [three] = useState(canAnimate3D)
  const flat = (
    <TileWord word="schmubble" scores={scores} float className="text-[30px] sm:text-[44px]" />
  )
  if (!three) return <div className="mb-8">{flat}</div>
  return (
    <div className="mb-4 h-[72px] w-full max-w-[560px] sm:h-[96px]">
      <Suspense fallback={flat}>
        <TileHero word="schmubble" scores={scores} />
      </Suspense>
    </div>
  )
}

export default function Landing() {
  const { t } = useTranslation()
  const me = useMe()
  const loggedIn = !!me.data

  return (
    <div className="min-h-dvh">
      <header className="mx-auto flex h-16 max-w-5xl items-center justify-between px-4 safe-top">
        <Logo />
        <div className="flex items-center gap-3">
          <LanguageSwitch />
          {!loggedIn && (
            <Link
              to="/login"
              className="hidden text-sm font-medium text-fg-muted hover:text-fg sm:inline"
            >
              {t('landing.login')}
            </Link>
          )}
        </div>
      </header>

      <main className="mx-auto max-w-5xl px-4">
        <section className="grid items-center gap-12 py-10 sm:py-16 lg:grid-cols-[1.1fr_1fr]">
          <div>
            <Hero />
            <h1 className="font-serif text-4xl leading-[1.05] font-semibold tracking-tight sm:text-6xl">
              {t('landing.title')}
            </h1>
            <p className="mt-5 max-w-lg text-lg text-fg-muted">{t('landing.lead')}</p>
            <div className="mt-8 flex flex-wrap gap-3">
              <Link
                to={loggedIn ? '/play' : '/register'}
                className="inline-flex h-12 items-center rounded-md bg-primary px-6 font-medium text-on-primary shadow-sm transition-colors hover:bg-primary-hover"
              >
                {loggedIn ? t('landing.toGames') : t('landing.start')}
              </Link>
              {!loggedIn && (
                <Link
                  to="/login"
                  className="inline-flex h-12 items-center rounded-md border border-line bg-surface px-6 font-medium transition-colors hover:bg-surface-2"
                >
                  {t('landing.login')}
                </Link>
              )}
            </div>
          </div>
          <div className="flex justify-center lg:justify-end">
            <BoardCorner />
          </div>
        </section>

        <section className="grid gap-4 pb-20 sm:grid-cols-3">
          <Feature icon={<Clock className="size-5" />} title={t('landing.features.async.title')}>
            {t('landing.features.async.text')}
          </Feature>
          <Feature icon={<Bot className="size-5" />} title={t('landing.features.friends.title')}>
            {t('landing.features.friends.text')}
          </Feature>
          <Feature
            icon={<Sparkles className="size-5" />}
            title={t('landing.features.preview.title')}
          >
            {t('landing.features.preview.text')}
          </Feature>
        </section>
      </main>
    </div>
  )
}
