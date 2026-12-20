import { type FormEvent, type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link, Navigate, useNavigate, useSearchParams } from 'react-router'

import { ApiError } from '@/api/client'
import { useAuthConfig, useLogin, useMe, useRegister } from '@/api/hooks'
import { LanguageSwitch } from '@/components/LanguageSwitch'
import { Logo } from '@/components/Logo'
import { SSOLogin } from '@/components/SSO'
import { Button, Field, FullPageSpinner } from '@/components/ui'
import { currentLocale, errorMessage } from '@/i18n'

/** Only allow redirects to paths of this site after login. */
function safeNext(next: string | null): string {
  return next?.startsWith('/') && !next.startsWith('//') ? next : '/play'
}

/**
 * The login provider comes in as a prop: loading the config again in here would
 * loop when it fails, the pages show a spinner instead of the frame meanwhile.
 */
function AuthFrame({
  title,
  children,
  footer,
  ssoName,
}: {
  title: string
  children: ReactNode
  footer: ReactNode
  ssoName?: string
}) {
  return (
    <div className="flex min-h-dvh flex-col">
      <header className="mx-auto flex h-16 w-full max-w-5xl items-center justify-between px-4 safe-top">
        <Link to="/">
          <Logo />
        </Link>
        <LanguageSwitch />
      </header>
      <main className="flex flex-1 items-start justify-center px-4 pt-8 pb-16 sm:items-center sm:pt-0">
        <div className="w-full max-w-sm">
          <h1 className="mb-6 font-display text-3xl font-semibold tracking-tight">{title}</h1>
          {children}
          <SSOLogin name={ssoName} />
          {footer ? <p className="mt-6 text-center text-sm text-fg-muted">{footer}</p> : null}
        </div>
      </main>
    </div>
  )
}

function FormError({ error }: { error: unknown }) {
  if (!error) return null
  return (
    <p role="alert" className="rounded-md bg-danger-soft px-3 py-2 text-sm text-danger">
      {errorMessage(error)}
    </p>
  )
}

/** Takes the place of a form the server has turned off. */
function SSOOnly({ name }: { name?: string }) {
  const { t } = useTranslation()
  return <p className="rounded-md bg-surface-2 p-4 text-fg-muted">{t('auth.ssoOnly', { name })}</p>
}

export function Login() {
  const { t } = useTranslation()
  const me = useMe()
  const config = useAuthConfig()
  const login = useLogin()
  const navigate = useNavigate()
  const [params] = useSearchParams()
  const [username, setUsername] = useState('')
  const [password, setPassword] = useState('')

  // Wait for the config too, do not flash a form that may be turned off.
  if (me.isPending || config.isPending) return <FullPageSpinner />
  if (me.data) return <Navigate to={safeNext(params.get('next'))} replace />

  const submit = (e: FormEvent) => {
    e.preventDefault()
    login.mutate(
      { username, password },
      { onSuccess: () => void navigate(safeNext(params.get('next')), { replace: true }) },
    )
  }

  return (
    <AuthFrame
      title={t('auth.loginTitle')}
      ssoName={config.data?.ssoName}
      footer={
        (config.data?.passwordRegistrationEnabled ?? true) ? (
          <>
            {t('auth.noAccount')}{' '}
            <Link to="/register" className="font-medium text-primary-ink hover:underline">
              {t('auth.toRegister')}
            </Link>
          </>
        ) : null
      }
    >
      {(config.data?.passwordLoginEnabled ?? true) ? (
        <form onSubmit={submit} className="flex flex-col gap-4">
          <Field
            label={t('auth.username')}
            autoComplete="username"
            autoCapitalize="none"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            autoFocus
          />
          <Field
            label={t('auth.password')}
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <FormError error={login.error} />
          <Button type="submit" size="lg" loading={login.isPending}>
            {t('auth.login')}
          </Button>
        </form>
      ) : (
        <SSOOnly name={config.data?.ssoName} />
      )}
    </AuthFrame>
  )
}

export function Register() {
  const { t } = useTranslation()
  const me = useMe()
  const config = useAuthConfig()
  const register = useRegister()
  const navigate = useNavigate()
  const [username, setUsername] = useState('')
  const [displayName, setDisplayName] = useState('')
  const [password, setPassword] = useState('')

  if (me.isPending || config.isPending) return <FullPageSpinner />
  if (me.data) return <Navigate to="/play" replace />

  const fieldErrors = register.error instanceof ApiError ? register.error.fieldErrors : {}
  const submit = (e: FormEvent) => {
    e.preventDefault()
    register.mutate(
      { username, password, displayName: displayName.trim() || undefined, locale: currentLocale() },
      { onSuccess: () => void navigate('/play', { replace: true }) },
    )
  }

  return (
    <AuthFrame
      title={t('auth.registerTitle')}
      ssoName={config.data?.ssoName}
      footer={
        <>
          {t('auth.haveAccount')}{' '}
          <Link to="/login" className="font-medium text-primary-ink hover:underline">
            {t('auth.toLogin')}
          </Link>
        </>
      }
    >
      {config.data && !config.data.passwordRegistrationEnabled ? (
        <SSOOnly name={config.data.ssoName} />
      ) : (
        <form onSubmit={submit} className="flex flex-col gap-4">
          <Field
            label={t('auth.username')}
            hint={t('auth.usernameHint')}
            error={fieldErrors.username ? t('auth.usernameHint') : undefined}
            autoComplete="username"
            autoCapitalize="none"
            minLength={3}
            maxLength={24}
            pattern="[A-Za-z0-9._\-]+"
            value={username}
            onChange={(e) => setUsername(e.target.value)}
            required
            autoFocus
          />
          <Field
            label={t('auth.displayName')}
            hint={t('auth.displayNameHint')}
            autoComplete="nickname"
            maxLength={32}
            value={displayName}
            onChange={(e) => setDisplayName(e.target.value)}
          />
          <Field
            label={t('auth.password')}
            hint={t('auth.passwordHint')}
            error={fieldErrors.password ? t('auth.passwordHint') : undefined}
            type="password"
            autoComplete="new-password"
            minLength={8}
            maxLength={128}
            value={password}
            onChange={(e) => setPassword(e.target.value)}
            required
          />
          <FormError error={register.error} />
          <Button type="submit" size="lg" loading={register.isPending}>
            {t('auth.register')}
          </Button>
        </form>
      )}
    </AuthFrame>
  )
}
