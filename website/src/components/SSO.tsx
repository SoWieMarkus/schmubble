import { useTranslation } from 'react-i18next'
import { useSearchParams } from 'react-router'

import { useAuthConfig, useSSO, useUnlinkSSO } from '@/api/hooks'
import { Button } from '@/components/ui'
import { currentLocale, errorCodeMessage, errorMessage } from '@/i18n'

/** Why the way through the login provider failed, if it just did. */
function SSOError({ error }: { error: Error | null }) {
  const [params] = useSearchParams()
  const code = params.get('ssoError')
  if (!error && !code) return null
  return (
    <p role="alert" className="mt-3 rounded-md bg-danger-soft px-3 py-2 text-sm text-danger">
      {error ? errorMessage(error) : errorCodeMessage(code ?? undefined)}
    </p>
  )
}

/** Login through the provider called name, below the form. Nothing without one. */
export function SSOLogin({ name }: { name?: string }) {
  const { t } = useTranslation()
  const start = useSSO('/auth/sso')
  if (!name) return null
  return (
    <div className="mt-4">
      <Button
        variant="secondary"
        size="lg"
        className="w-full"
        loading={start.isPending}
        onClick={() => start.mutate(currentLocale())}
      >
        {t('auth.sso', { name })}
      </Button>
      <SSOError error={start.error} />
    </div>
  )
}

/** Links the account with the provider. */
export function SSOSettings({ linked, locked }: { linked: boolean; locked: boolean }) {
  const { t } = useTranslation()
  const passwordLogin = useAuthConfig().data?.passwordLoginEnabled ?? true
  const link = useSSO('/account/sso')
  const unlink = useUnlinkSSO()
  return (
    <>
      <p className="mb-4 text-sm text-fg-muted">
        {t(linked ? 'settings.ssoLinked' : 'settings.ssoNotLinked')}
      </p>
      {!linked ? (
        <Button
          variant="secondary"
          disabled={locked}
          loading={link.isPending}
          onClick={() => link.mutate(currentLocale())}
        >
          {t('settings.link')}
        </Button>
      ) : passwordLogin ? (
        // Without passwords the provider is the only way into the account.
        <Button
          variant="secondary"
          disabled={locked}
          loading={unlink.isPending}
          onClick={() => unlink.mutate()}
        >
          {t('settings.unlink')}
        </Button>
      ) : null}
      <SSOError error={link.error ?? unlink.error} />
    </>
  )
}
