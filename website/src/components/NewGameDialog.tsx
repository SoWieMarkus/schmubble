import { Check, Sparkles, X } from 'lucide-react'
import { useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'

import { useBoards, useBots, useCreateGame, useFriends, useLanguages } from '@/api/hooks'
import type { Assists, BotPersona, GameMode, UserSummary } from '@/api/types'
import { currentLocale, errorMessage } from '@/i18n'
import { cn } from '@/lib/cn'
import { flagUrl } from '@/lib/urls'

import { BotAvatar, UserAvatar } from './Avatar'
import { BoardPicker } from './BoardPicker'
import { ResponsiveDialog } from './Dialog'
import { Button, Segmented } from './ui'

const maxOpponents = 3
const modes: GameMode[] = ['classic', 'blitz', 'marathon']

type Opponent = { kind: 'friend'; user: UserSummary } | { kind: 'bot'; bot: BotPersona }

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
  const [language, setLanguage] = useState<string>(currentLocale())
  const bots = useBots(language)
  const boards = useBoards()
  const create = useCreateGame()
  const [opponents, setOpponents] = useState<Opponent[]>([])
  const [mode, setMode] = useState<GameMode>('classic')
  // The board of classic games. It is kept while another mode is chosen.
  const [board, setBoard] = useState('default')
  const [assists, setAssists] = useState<Assists>({ moveRating: false, noMove: false })

  // Every mode but the classic one has a single board, which decides the mode.
  const classicBoards = (boards.data ?? []).filter((b) => b.mode === 'classic')
  const modeBoards = {
    classic: classicBoards.find((b) => b.id === board),
    blitz: boards.data?.find((b) => b.mode === 'blitz'),
    marathon: boards.data?.find((b) => b.mode === 'marathon'),
  }

  const full = opponents.length >= maxOpponents
  const isChosen = (id: number) => opponents.some((o) => o.kind === 'friend' && o.user.id === id)

  const toggleFriend = (user: UserSummary) => {
    if (isChosen(user.id)) {
      setOpponents((o) => o.filter((x) => !(x.kind === 'friend' && x.user.id === user.id)))
    } else if (!full) {
      setOpponents((o) => [...o, { kind: 'friend', user }])
    }
  }
  const isBotChosen = (id: string) => opponents.some((o) => o.kind === 'bot' && o.bot.id === id)
  const toggleBot = (bot: BotPersona) => {
    if (isBotChosen(bot.id)) {
      setOpponents((o) => o.filter((x) => !(x.kind === 'bot' && x.bot.id === bot.id)))
    } else if (!full) {
      setOpponents((o) => [...o, { kind: 'bot', bot }])
    }
  }
  // Chosen bots keep the name they had when picked; show the persona of the
  // language chosen now.
  const botName = (bot: BotPersona) => bots.data?.find((b) => b.id === bot.id)?.name ?? bot.name
  const remove = (index: number) => setOpponents((o) => o.filter((_, i) => i !== index))

  const submit = () => {
    create.mutate(
      {
        language,
        board: modeBoards[mode]?.id ?? board,
        assists,
        opponents: opponents.map((o) =>
          o.kind === 'friend' ? { userId: o.user.id } : { bot: o.bot.id },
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

        {boards.data && (
          <section>
            <h3 className="mb-2 text-sm font-semibold">{t('newGame.mode')}</h3>
            <Segmented
              wide
              label={t('newGame.mode')}
              value={mode}
              options={modes
                .filter((m) => modeBoards[m])
                .map((m) => ({ value: m, label: t(`newGame.modes.${m}.name`) }))}
              onChange={setMode}
            />
          </section>
        )}

        {mode === 'classic' && classicBoards.length > 1 && (
          <section>
            <h3 className="mb-2 text-sm font-semibold">{t('newGame.board')}</h3>
            <BoardPicker boards={classicBoards} value={board} onChange={setBoard} />
          </section>
        )}

        <section>
          <h3 className="mb-2 text-sm font-semibold">{t('newGame.assists')}</h3>
          <ul className="flex flex-col gap-2">
            {(['moveRating', 'noMove'] as const).map((key) => (
              <li key={key}>
                <button
                  type="button"
                  role="switch"
                  aria-checked={assists[key]}
                  aria-label={t(`newGame.${key}.name`)}
                  onClick={() => setAssists((a) => ({ ...a, [key]: !a[key] }))}
                  className={cn(
                    'flex w-full cursor-pointer items-center gap-3 rounded-md border px-3 py-2.5 text-left transition-colors hover:bg-surface-2',
                    assists[key]
                      ? 'border-primary-ink bg-primary-soft hover:bg-primary-soft'
                      : 'border-line',
                  )}
                >
                  <span className="min-w-0 flex-1">
                    <span className="block text-sm font-medium">{t(`newGame.${key}.name`)}</span>
                    <span className="block text-xs text-fg-muted">{t(`newGame.${key}.hint`)}</span>
                  </span>
                  <span
                    aria-hidden
                    className={cn(
                      'relative h-6 w-10 shrink-0 rounded-full transition-colors',
                      assists[key] ? 'bg-primary' : 'bg-surface-3',
                    )}
                  >
                    <span
                      className={cn(
                        'absolute top-1 left-1 size-4 rounded-full bg-white shadow transition-transform',
                        assists[key] && 'translate-x-4',
                      )}
                    />
                  </span>
                </button>
              </li>
            ))}
          </ul>
        </section>

        <section>
          <h3 className="mb-3 text-sm font-semibold">
            {t('newGame.opponents')}{' '}
            <span className="font-normal text-fg-subtle tabular">
              {opponents.length}/{maxOpponents}
            </span>
          </h3>

          {opponents.length > 0 && (
            <ul className="mb-4 flex flex-wrap gap-2">
              {opponents.map((o, i) => (
                <li
                  key={o.kind === 'friend' ? `f${o.user.id}` : `b${o.bot.id}`}
                  className="flex h-9 items-center gap-2 rounded-full border border-line bg-surface-2 pr-1 pl-1"
                >
                  {o.kind === 'friend' ? (
                    <UserAvatar user={o.user} size="sm" className="size-7" />
                  ) : (
                    <BotAvatar
                      level={o.bot.level}
                      botId={o.bot.id}
                      language={language}
                      size="sm"
                      className="size-7"
                    />
                  )}
                  <span className="text-sm font-medium">
                    {o.kind === 'friend' ? o.user.displayName : botName(o.bot)}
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

          <h4 className="mb-2 text-xs font-semibold tracking-wide text-fg-muted uppercase">
            {t('newGame.bots')}
          </h4>
          <ul className="mb-4 grid grid-cols-2 gap-2 sm:grid-cols-3">
            {(bots.data ?? []).map((bot) => {
              const chosen = isBotChosen(bot.id)
              return (
                <li key={bot.id}>
                  <button
                    type="button"
                    disabled={!chosen && full}
                    onClick={() => toggleBot(bot)}
                    aria-pressed={chosen}
                    className={cn(
                      'relative flex w-full cursor-pointer items-center gap-2 rounded-md border px-2 py-2 text-left transition-colors hover:bg-surface-2 disabled:cursor-not-allowed disabled:opacity-50',
                      chosen
                        ? 'border-primary-ink bg-primary-soft hover:bg-primary-soft'
                        : 'border-line',
                    )}
                  >
                    <BotAvatar level={bot.level} botId={bot.id} language={language} size="sm" />
                    <span className="min-w-0 flex-1">
                      <span className="block truncate text-sm font-medium">{bot.name}</span>
                      <span className="flex items-center gap-1 text-xs text-fg-muted">
                        {t(`bots.level.${bot.level}`)}
                        {bot.seasonal && (
                          <Sparkles
                            className="size-3 text-primary-ink"
                            aria-label={t('bots.seasonal')}
                          />
                        )}
                      </span>
                    </span>
                    {chosen && <Check className="size-4 shrink-0 text-primary-ink" />}
                  </button>
                </li>
              )
            })}
          </ul>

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
