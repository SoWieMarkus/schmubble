import { Lock, LogOut, Monitor, Moon, Sun, Trash2 } from 'lucide-react'
import { type FormEvent, type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, useNavigate } from 'react-router'
import { toast } from 'sonner'

import {
  useAvatars,
  useChangePassword,
  useCurrentUser,
  useDeleteAccount,
  useLogout,
  useRevokeSession,
  useSessions,
  useProgress,
  useUpdateProfile,
} from '@/api/hooks'
import type { Locale } from '@/api/types'
import { ResponsiveDialog } from '@/components/Dialog'
import { Badge, Button, Card, Field, PageTitle } from '@/components/ui'
import { errorMessage, locales, setLocale } from '@/i18n'
import { cn } from '@/lib/cn'
import { relativeTime } from '@/lib/format'
import { DEFAULT_AVATAR, avatarUrl } from '@/lib/urls'
import { type Theme, getTheme, setTheme } from '@/lib/theme'

function Section({ title, children }: { title: string; children: ReactNode }) {
  return (
    <Card className="mb-4">
      <h2 className="mb-4 font-display text-xl font-semibold">{title}</h2>
      {children}
    </Card>
  )
}

function Segmented<T extends string>({
  value,
  options,
  onChange,
  label,
}: {
  value: T
  options: { value: T; label: string; icon?: ReactNode }[]
  onChange: (v: T) => void
  label: string
}) {
  return (
    <div
      role="radiogroup"
      aria-label={label}
      className="inline-flex rounded-md border border-line bg-surface-2 p-0.5"
    >
      {options.map((o) => (
        <button
          key={o.value}
          type="button"
          role="radio"
          aria-checked={value === o.value}
          onClick={() => onChange(o.value)}
          className={cn(
            'inline-flex h-9 cursor-pointer items-center gap-1.5 rounded px-3 text-sm font-medium transition-colors',
            value === o.value ? 'bg-surface text-fg shadow-sm' : 'text-fg-muted hover:text-fg',
          )}
        >
          {o.icon}
          {o.label}
        </button>
      ))}
    </div>
  )
}

function ProfileSection() {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const avatars = useAvatars()
  const progress = useProgress()
  const update = useUpdateProfile()
  const [displayName, setDisplayName] = useState(me.displayName)
  const [avatar, setAvatar] = useState(me.avatar)

  // The default and the current avatar can always be picked, others unlock
  // with levels. Until the progress loaded nothing is shown as locked.
  const unlockLevel = (name: string) =>
    progress.data?.items.find((i) => i.kind === 'avatar' && i.name === name)?.level
  const owned = (name: string) =>
    name === DEFAULT_AVATAR ||
    name === me.avatar ||
    !progress.data ||
    progress.data.items.some((i) => i.kind === 'avatar' && i.name === name && i.unlocked)

  const save = (e: FormEvent) => {
    e.preventDefault()
    update.mutate(
      { displayName, avatar, locale: me.locale },
      {
        onSuccess: () => toast.success(t('common.saved')),
        onError: (err) => toast.error(errorMessage(err)),
      },
    )
  }

  return (
    <Section title={t('settings.profile')}>
      <form onSubmit={save} className="flex flex-col gap-5">
        <Field
          label={t('auth.displayName')}
          value={displayName}
          maxLength={32}
          required
          onChange={(e) => setDisplayName(e.target.value)}
        />
        <div>
          <div className="mb-2 text-sm font-medium">{t('settings.avatar')}</div>
          <div className="flex flex-wrap gap-3">
            {(avatars.data ?? []).map((name) =>
              owned(name) ? (
                <button
                  key={name}
                  type="button"
                  onClick={() => setAvatar(name)}
                  aria-pressed={avatar === name}
                  aria-label={name}
                  className={cn(
                    'size-16 cursor-pointer overflow-hidden rounded-full ring-2 ring-offset-2 ring-offset-surface transition',
                    avatar === name
                      ? 'ring-primary-ink'
                      : 'ring-transparent hover:ring-line-strong',
                  )}
                >
                  <img src={avatarUrl(name)} alt="" className="size-full object-cover" />
                </button>
              ) : (
                <Link
                  key={name}
                  to="/progress"
                  aria-label={`${name} (${t('progress.unlocksAt', { level: unlockLevel(name) })})`}
                  title={t('progress.unlocksAt', { level: unlockLevel(name) })}
                  className="relative size-16 overflow-hidden rounded-full opacity-50 grayscale transition hover:opacity-80 hover:grayscale-0"
                >
                  <img src={avatarUrl(name)} alt="" className="size-full object-cover" />
                  <Lock className="absolute inset-0 m-auto size-4 text-white drop-shadow" />
                </Link>
              ),
            )}
          </div>
        </div>
        <div>
          <Button type="submit" loading={update.isPending}>
            {t('common.save')}
          </Button>
        </div>
      </form>
    </Section>
  )
}

function AppearanceSection() {
  const { t, i18n } = useTranslation()
  const me = useCurrentUser()
  const update = useUpdateProfile()
  const [theme, setThemeState] = useState<Theme>(getTheme())

  const changeLocale = (locale: Locale) => {
    setLocale(locale)
    update.mutate(
      { displayName: me.displayName, avatar: me.avatar, locale },
      { onError: (err) => toast.error(errorMessage(err)) },
    )
  }

  return (
    <Section title={t('settings.appearance')}>
      <div className="flex flex-col gap-5">
        <div className="flex flex-wrap items-center justify-between gap-3">
          <span className="text-sm font-medium">{t('settings.uiLanguage')}</span>
          <Segmented
            label={t('settings.uiLanguage')}
            value={i18n.language === 'de' ? 'de' : 'en'}
            options={locales.map((l) => ({ value: l, label: t(`common.languages.${l}`) }))}
            onChange={changeLocale}
          />
        </div>
        <div className="flex flex-wrap items-center justify-between gap-3">
          <span className="text-sm font-medium">{t('settings.theme')}</span>
          <Segmented<Theme>
            label={t('settings.theme')}
            value={theme}
            options={[
              {
                value: 'system',
                label: t('settings.themes.system'),
                icon: <Monitor className="size-4" />,
              },
              {
                value: 'light',
                label: t('settings.themes.light'),
                icon: <Sun className="size-4" />,
              },
              {
                value: 'dark',
                label: t('settings.themes.dark'),
                icon: <Moon className="size-4" />,
              },
            ]}
            onChange={(v) => {
              setTheme(v)
              setThemeState(v)
            }}
          />
        </div>
      </div>
    </Section>
  )
}

function PasswordSection() {
  const { t } = useTranslation()
  const change = useChangePassword()
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')

  const submit = (e: FormEvent) => {
    e.preventDefault()
    change.mutate(
      { currentPassword: current, newPassword: next },
      {
        onSuccess: () => {
          toast.success(t('settings.passwordChanged'))
          setCurrent('')
          setNext('')
        },
        onError: (err) => toast.error(errorMessage(err)),
      },
    )
  }

  return (
    <Section title={t('settings.password')}>
      <form onSubmit={submit} className="flex flex-col gap-4">
        <Field
          label={t('settings.currentPassword')}
          type="password"
          autoComplete="current-password"
          value={current}
          onChange={(e) => setCurrent(e.target.value)}
          required
        />
        <Field
          label={t('settings.newPassword')}
          hint={t('auth.passwordHint')}
          type="password"
          autoComplete="new-password"
          minLength={8}
          value={next}
          onChange={(e) => setNext(e.target.value)}
          required
        />
        <div>
          <Button type="submit" variant="secondary" loading={change.isPending}>
            {t('settings.changePassword')}
          </Button>
        </div>
      </form>
    </Section>
  )
}

function SessionsSection() {
  const { t } = useTranslation()
  const sessions = useSessions()
  const revoke = useRevokeSession()
  return (
    <Section title={t('settings.sessions')}>
      <ul className="flex flex-col divide-y divide-line">
        {(sessions.data ?? []).map((s) => (
          <li key={s.id} className="flex items-center gap-3 py-3">
            <div className="min-w-0 flex-1">
              <div className="truncate text-sm font-medium">{s.userAgent || '—'}</div>
              <div className="text-xs text-fg-muted">
                {s.ip} · {t('settings.lastSeen', { time: relativeTime(s.lastSeenAt) })}
              </div>
            </div>
            {s.current ? (
              <Badge tone="primary">{t('settings.thisDevice')}</Badge>
            ) : (
              <Button size="sm" variant="ghost" onClick={() => revoke.mutate(s.id)}>
                {t('settings.revoke')}
              </Button>
            )}
          </li>
        ))}
      </ul>
    </Section>
  )
}

/** Logging out and deleting the account; the dialog explains what deleting costs. */
function AccountSection() {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const logout = useLogout()
  const del = useDeleteAccount()
  const [open, setOpen] = useState(false)
  const [password, setPassword] = useState('')

  return (
    <Section title={t('settings.account')}>
      <div className="flex flex-wrap gap-2">
        <Button
          variant="secondary"
          loading={logout.isPending}
          onClick={() => logout.mutate(undefined, { onSettled: () => void navigate('/') })}
        >
          <LogOut className="size-4" />
          {t('nav.logout')}
        </Button>
        <Button variant="danger" onClick={() => setOpen(true)}>
          <Trash2 className="size-4" />
          {t('settings.delete')}
        </Button>
      </div>
      <ResponsiveDialog
        open={open}
        onOpenChange={setOpen}
        title={t('settings.delete')}
        description={t('settings.dangerHint')}
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="danger"
              disabled={!password}
              loading={del.isPending}
              onClick={() =>
                del.mutate(password, {
                  onSuccess: () => void navigate('/', { replace: true }),
                  onError: (err) => toast.error(errorMessage(err)),
                })
              }
            >
              {t('settings.delete')}
            </Button>
          </div>
        }
      >
        <Field
          label={t('settings.deleteConfirm')}
          type="password"
          autoComplete="current-password"
          value={password}
          onChange={(e) => setPassword(e.target.value)}
        />
      </ResponsiveDialog>
    </Section>
  )
}

export default function Settings() {
  const { t } = useTranslation()
  return (
    <div className="mx-auto max-w-2xl">
      <PageTitle>{t('settings.title')}</PageTitle>
      <ProfileSection />
      <AppearanceSection />
      <PasswordSection />
      <SessionsSection />
      <AccountSection />
    </div>
  )
}
