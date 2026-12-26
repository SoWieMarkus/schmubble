import { Switch } from 'radix-ui'
import { type ReactNode, useId } from 'react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { usePushStatus, useSavePushSettings, useTogglePush } from '@/api/push'
import type { PushSettings } from '@/api/types'
import { errorMessage } from '@/i18n'
import { pushEnabled, pushSupport, timeZone } from '@/lib/push'

import { Input, Spinner } from './ui'

function Row({
  title,
  hint,
  children,
}: {
  title: string
  hint?: string
  children: (id: string) => ReactNode
}) {
  const id = useId()
  return (
    <div className="flex items-center justify-between gap-4">
      <label htmlFor={id} className="min-w-0">
        <span className="block text-sm font-medium">{title}</span>
        {hint ? <span className="block text-xs text-fg-muted">{hint}</span> : null}
      </label>
      {children(id)}
    </div>
  )
}

function Toggle({
  id,
  on,
  disabled,
  onChange,
}: {
  id: string
  on: boolean
  disabled?: boolean
  onChange: (on: boolean) => void
}) {
  return (
    <Switch.Root
      id={id}
      checked={on}
      disabled={disabled}
      onCheckedChange={onChange}
      className="h-7 w-12 shrink-0 cursor-pointer rounded-full bg-line p-1 transition-colors disabled:opacity-50 data-[state=checked]:bg-primary"
    >
      <Switch.Thumb className="block size-5 rounded-full bg-white shadow-sm transition-transform data-[state=checked]:translate-x-5" />
    </Switch.Root>
  )
}

/** What the user is notified about while the website is closed. */
export function NotificationSettings() {
  const { t } = useTranslation()
  const support = pushSupport()
  const status = usePushStatus(support === 'yes').data
  const toggle = useTogglePush()
  const save = useSavePushSettings()

  if (support !== 'yes') {
    return (
      <p className="text-sm text-fg-muted">
        {t(support === 'install' ? 'settings.push.install' : 'settings.push.unsupported')}
      </p>
    )
  }
  if (!status) return <Spinner />

  const { settings } = status
  const enabled = status.subscribed && pushEnabled()
  const change = (changed: Partial<PushSettings>) =>
    save.mutate(
      { ...settings, ...changed, timeZone: timeZone() },
      { onError: (err) => toast.error(errorMessage(err)) },
    )

  return (
    <div className="flex flex-col gap-5">
      <Row title={t('settings.push.device')} hint={t('settings.push.deviceHint')}>
        {(id) => (
          <Toggle
            id={id}
            on={enabled}
            disabled={toggle.isPending}
            onChange={(on) =>
              toggle.mutate(
                { on, publicKey: status.webPublicKey },
                {
                  onSuccess: (allowed) => {
                    if (!allowed) toast.error(t('settings.push.blocked'))
                  },
                  onError: (err) => toast.error(errorMessage(err)),
                },
              )
            }
          />
        )}
      </Row>
      {enabled ? (
        <>
          <Row title={t('settings.push.turns')} hint={t('settings.push.turnsHint')}>
            {(id) => <Toggle id={id} on={settings.turns} onChange={(turns) => change({ turns })} />}
          </Row>
          <Row title={t('settings.push.invites')} hint={t('settings.push.invitesHint')}>
            {(id) => (
              <Toggle id={id} on={settings.invites} onChange={(invites) => change({ invites })} />
            )}
          </Row>
          <Row title={t('settings.push.daily')} hint={t('settings.push.dailyHint')}>
            {(id) => <Toggle id={id} on={settings.daily} onChange={(daily) => change({ daily })} />}
          </Row>
          {settings.daily ? (
            <Row title={t('settings.push.dailyTime')}>
              {(id) => (
                <Input
                  id={id}
                  type="time"
                  // Saved when the field is left: typing passes through times nobody means.
                  key={settings.dailyTime}
                  defaultValue={settings.dailyTime}
                  onBlur={(e) => {
                    const dailyTime = e.target.value
                    if (dailyTime && dailyTime !== settings.dailyTime) change({ dailyTime })
                  }}
                  className="w-32"
                />
              )}
            </Row>
          ) : null}
        </>
      ) : null}
    </div>
  )
}
