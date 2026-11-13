import { Check, Plus, X } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'

import { useCreateGame, useFriends, useLanguages } from '@/api/hooks'
import type { BotLevel, UserSummary } from '@/api/types'
import { currentLocale, errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { flagUrl } from '@/lib/urls'

import { BotAvatar, UserAvatar } from './Avatar'
import { ResponsiveDialog } from './Dialog'
import { Button } from './ui'

const maxOpponents = 3
const levels: BotLevel[] = ['easy', 'medium', 'hard']

type Opponent =
  | { kind: 'friend'; user: UserSummary }
  | { kind: 'bot'; level: BotLevel; key: number }

export function NewGameDialog({
  open,
  onOpenChange,
}: {
  open: boolean
  onOpenChange: (o: boolean) => void
}) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const languages = useLanguages()
  const friends = useFriends()
  const create = useCreateGame()
  const [language, setLanguage] = useState<string>(currentLocale())
  const [opponents, setOpponents] = useState<Opponent[]>([])
  const [botKey, setBotKey] = useState(0)

  const full = opponents.length >= maxOpponents
  const isChosen = (id: number) => opponents.some((o) => o.kind === 'friend' && o.user.id === id)

  const toggleFriend = (user: UserSummary) => {
    if (isChosen(user.id)) {
      setOpponents((o) => o.filter((x) => !(x.kind === 'friend' && x.user.id === user.id)))
    } else if (!full) {
      setOpponents((o) => [...o, { kind: 'friend', user }])
    }
  }
  const addBot = (level: BotLevel) => {
    if (full) return
    setOpponents((o) => [...o, { kind: 'bot', level, key: botKey }])
    setBotKey((k) => k + 1)
  }
  const remove = (index: number) => setOpponents((o) => o.filter((_, i) => i !== index))

  const submit = () => {
    create.mutate(
      {
        language,
        opponents: opponents.map((o) =>
          o.kind === 'friend' ? { userId: o.user.id } : { bot: o.level },
        ),
      },
      {
        onSuccess: ({ id }) => {
          onOpenChange(false)
          setOpponents([])
          void navigate(`/games/${id}`)
        },
      },
    )
  }

  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={onOpenChange}
      title={t('newGame.title')}
      footer={
        <div className="flex flex-col gap-2">
          {create.error && <p className="text-sm text-danger">{errorMessage(create.error)}</p>}
          <Button
            size="lg"
            className="w-full"
            disabled={opponents.length === 0}
            loading={create.isPending}
            onClick={submit}
          >
            {opponents.length === 0 ? t('newGame.needOpponent') : t('newGame.create')}
          </Button>
        </div>
      }
    >
      <div className="flex flex-col gap-6">
        <section>
          <h3 className="mb-2 text-sm font-semibold">{t('newGame.language')}</h3>
          <div className="flex gap-2">
            {(languages.data ?? []).map((l) => (
              <button
                key={l.code}
                type="button"
                onClick={() => setLanguage(l.code)}
                aria-pressed={language === l.code}
                className={cn(
                  'flex h-11 flex-1 cursor-pointer items-center justify-center gap-2 rounded-md border text-sm font-medium transition-colors',
                  language === l.code
                    ? 'border-primary-ink bg-primary-soft text-on-primary-soft'
                    : 'border-line hover:bg-surface-2',
                )}
              >
                <img
                  src={flagUrl(l.code)}
                  alt=""
                  className="h-3.5 w-5 rounded-[2px] object-cover"
                />
                {l.code === 'de' || l.code === 'en' ? t(`common.languages.${l.code}`) : l.code}
              </button>
            ))}
          </div>
        </section>

        <section>
          <h3 className="text-sm font-semibold">
            {t('newGame.opponents')}{' '}
            <span className="font-normal text-fg-subtle tabular">
              {opponents.length}/{maxOpponents}
            </span>
          </h3>
          <p className="mb-3 text-sm text-fg-muted">{t('newGame.opponentsHint')}</p>

          {opponents.length > 0 && (
            <ul className="mb-4 flex flex-wrap gap-2">
              {opponents.map((o, i) => (
                <li
                  key={o.kind === 'friend' ? `f${o.user.id}` : `b${o.key}`}
                  className="flex h-9 items-center gap-2 rounded-full border border-line bg-surface-2 pr-1 pl-1"
                >
                  {o.kind === 'friend' ? (
                    <UserAvatar user={o.user} size="sm" className="size-7" />
                  ) : (
                    <BotAvatar level={o.level} size="sm" className="size-7" />
                  )}
                  <span className="text-sm font-medium">
                    {o.kind === 'friend' ? o.user.displayName : t(`bots.${o.level}`)}
                  </span>
                  <button
                    type="button"
                    onClick={() => remove(i)}
                    aria-label={t('newGame.remove')}
                    className="inline-flex size-7 cursor-pointer items-center justify-center rounded-full text-fg-muted hover:bg-surface-3"
                  >
                    <X className="size-4" />
                  </button>
                </li>
              ))}
            </ul>
          )}

          <div className="mb-4 grid grid-cols-3 gap-2">
            {levels.map((level) => (
              <button
                key={level}
                type="button"
                disabled={full}
                onClick={() => addBot(level)}
                className="flex h-16 cursor-pointer flex-col items-center justify-center gap-1 rounded-md border border-line text-sm transition-colors hover:bg-surface-2 disabled:cursor-not-allowed disabled:opacity-50"
              >
                <BotAvatar level={level} size="sm" className="size-7" />
                <span className="flex items-center gap-1">
                  <Plus className="size-3.5" />
                  {t(`bots.level.${level}`)}
                </span>
              </button>
            ))}
          </div>

          <h4 className="mb-2 text-xs font-semibold tracking-wide text-fg-muted uppercase">
            {t('newGame.friends')}
          </h4>
          {friends.data && friends.data.friends.length === 0 ? (
            <p className="text-sm text-fg-subtle">{t('newGame.noFriends')}</p>
          ) : (
            <ul className="flex flex-col gap-1">
              {(friends.data?.friends ?? []).map((f) => {
                const chosen = isChosen(f.user.id)
                return (
                  <li key={f.user.id}>
                    <button
                      type="button"
                      disabled={!chosen && full}
                      onClick={() => toggleFriend(f.user)}
                      aria-pressed={chosen}
                      className={cn(
                        'flex w-full cursor-pointer items-center gap-3 rounded-md px-2 py-2 text-left transition-colors hover:bg-surface-2 disabled:cursor-not-allowed disabled:opacity-50',
                        chosen && 'bg-primary-soft hover:bg-primary-soft',
                      )}
                    >
                      <UserAvatar user={f.user} size="sm" online={f.online} />
                      <span className="flex-1">
                        <span className="block font-medium">{f.user.displayName}</span>
                        <span className="block text-xs text-fg-muted">@{f.user.username}</span>
                      </span>
                      {chosen && <Check className="size-5 text-primary-ink" />}
                    </button>
                  </li>
                )
              })}
            </ul>
          )}
          {full && <p className="mt-3 text-sm text-fg-subtle">{t('newGame.full')}</p>}
        </section>
      </div>
    </ResponsiveDialog>
  )
}
