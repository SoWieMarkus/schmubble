import { type FormEvent, type ReactNode, useId, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { useNavigate } from 'react-router'
import { toast } from 'sonner'

import {
  useAuthConfig,
  useChangePassword,
  useCurrentUser,
  useDeleteAccount,
  useRevokeSession,
  useSessions,
  useSignInMethods,
  useUpdateProfile,
} from '@/api/hooks'
import { ResponsiveDialog } from '@/components/Dialog'
import { SSOSettings } from '@/components/SSO'
import { Button, Field } from '@/components/ui'
import { errorMessage } from '@/i18n'
import { deviceName } from '@/lib/device'
import { relativeTime } from '@/lib/format'
import { useOnline } from '@/lib/hooks'

import { RowContent, Section, SettingsPage, rowClass } from './parts'

/** A dialog around a form. Its fields start fresh every time it opens. */
function FormDialog({
  open,
  onClose,
  title,
  description,
  submit,
  danger = false,
  disabled = false,
  pending,
  onSubmit,
  children,
}: {
  open: boolean
  onClose: () => void
  title: string
  description?: string
  /** Label of the submit button. */
  submit: string
  danger?: boolean
  disabled?: boolean
  pending: boolean
  onSubmit: () => void
  children: ReactNode
}) {
  const { t } = useTranslation()
  const online = useOnline()
  const formId = useId()
  return (
    <ResponsiveDialog
      open={open}
      onOpenChange={(next) => !next && onClose()}
      title={title}
      description={description}
      footer={
        <div className="flex justify-end gap-2">
          <Button variant="secondary" onClick={onClose}>
            {t('common.cancel')}
          </Button>
          <Button
            type="submit"
            form={formId}
            variant={danger ? 'danger' : 'primary'}
            disabled={disabled || !online}
            loading={pending}
          >
            {submit}
          </Button>
        </div>
      }
    >
      <form
        id={formId}
        className="flex flex-col gap-4 py-1"
        onSubmit={(e: FormEvent) => {
          e.preventDefault()
          onSubmit()
        }}
      >
        {children}
      </form>
    </ResponsiveDialog>
  )
}

function NameRow({ locked }: { locked: boolean }) {
  const { t } = useTranslation()
  const me = useCurrentUser()
  const update = useUpdateProfile()
  /** Null while the dialog is closed. */
  const [name, setName] = useState<string | null>(null)
  return (
    <>
      <button
        type="button"
        className={rowClass}
        disabled={locked}
        onClick={() => setName(me.displayName)}
      >
        <RowContent title={t('auth.displayName')} value={me.displayName} />
      </button>
      <FormDialog
        open={name !== null}
        onClose={() => setName(null)}
        title={t('auth.displayName')}
        submit={t('common.save')}
        pending={update.isPending}
        onSubmit={() =>
          update.mutate(
            { displayName: name ?? me.displayName, avatar: me.avatar, locale: me.locale },
            {
              onSuccess: () => {
                toast.success(t('common.saved'))
                setName(null)
              },
              onError: (err) => toast.error(errorMessage(err)),
            },
          )
        }
      >
        <Field
          label={t('auth.displayName')}
          value={name ?? ''}
          maxLength={32}
          required
          onChange={(e) => setName(e.target.value)}
        />
      </FormDialog>
    </>
  )
}

/** Accounts that came from the login provider set their first password here. */
function PasswordRow({ hasPassword, locked }: { hasPassword: boolean; locked: boolean }) {
  const { t } = useTranslation()
  const change = useChangePassword()
  const [open, setOpen] = useState(false)
  const [current, setCurrent] = useState('')
  const [next, setNext] = useState('')
  const label = t(hasPassword ? 'settings.changePassword' : 'settings.setPassword')

  const close = () => {
    setOpen(false)
    setCurrent('')
    setNext('')
  }

  return (
    <>
      <button type="button" className={rowClass} disabled={locked} onClick={() => setOpen(true)}>
        <RowContent title={label} />
      </button>
      <FormDialog
        open={open}
        onClose={close}
        title={label}
        submit={t('common.save')}
        pending={change.isPending}
        onSubmit={() =>
          change.mutate(
            { currentPassword: current, newPassword: next },
            {
              onSuccess: () => {
                toast.success(t('settings.passwordChanged'))
                close()
              },
              onError: (err) => toast.error(errorMessage(err)),
            },
          )
        }
      >
        {hasPassword ? (
          <Field
            label={t('settings.currentPassword')}
            type="password"
            autoComplete="current-password"
            value={current}
            onChange={(e) => setCurrent(e.target.value)}
            required
          />
        ) : null}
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
      </FormDialog>
    </>
  )
}

function Sessions({ locked }: { locked: boolean }) {
  const { t } = useTranslation()
  const sessions = useSessions().data
  const revoke = useRevokeSession()
  return (
    <Section title={t('settings.sessions')}>
      {!sessions && locked ? (
        <p className="text-sm text-fg-muted">{t('settings.notLoaded')}</p>
      ) : null}
      <ul className="flex flex-col divide-y divide-line">
        {(sessions ?? []).map((s) => (
          <li key={s.id} className="flex items-center gap-3 py-3">
            <div className="min-w-0 flex-1" title={s.ip}>
              <div className="truncate text-sm font-medium">{deviceName(s.userAgent) || s.ip}</div>
              <div className="text-xs text-fg-muted">
                {t('settings.lastSeen', { time: relativeTime(s.lastSeenAt) })}
              </div>
            </div>
            {s.current ? (
              <span className="text-sm text-fg-muted">{t('settings.thisDevice')}</span>
            ) : (
              <Button
                size="sm"
                variant="ghost"
                disabled={locked}
                onClick={() =>
                  revoke.mutate(s.id, { onError: (err) => toast.error(errorMessage(err)) })
                }
              >
                {t('settings.revoke')}
              </Button>
            )}
          </li>
        ))}
      </ul>
    </Section>
  )
}

/** Deleting the account; the dialog explains what that costs. */
function DeleteAccount({ hasPassword, locked }: { hasPassword: boolean; locked: boolean }) {
  const { t } = useTranslation()
  const navigate = useNavigate()
  const del = useDeleteAccount()
  const [open, setOpen] = useState(false)
  const [password, setPassword] = useState('')

  return (
    <>
      <Button variant="secondary" disabled={locked} onClick={() => setOpen(true)}>
        {t('settings.delete')}
      </Button>
      <FormDialog
        open={open}
        onClose={() => {
          setOpen(false)
          setPassword('')
        }}
        title={t('settings.delete')}
        submit={t('settings.delete')}
        danger
        disabled={hasPassword && !password}
        pending={del.isPending}
        onSubmit={() =>
          del.mutate(password, {
            onSuccess: () => void navigate('/', { replace: true }),
            onError: (err) => toast.error(errorMessage(err)),
          })
        }
      >
        {hasPassword ? (
          <Field
            label={t('settings.deleteConfirm')}
            type="password"
            autoComplete="current-password"
            value={password}
            onChange={(e) => setPassword(e.target.value)}
          />
        ) : null}
      </FormDialog>
    </>
  )
}

export function AccountSettings() {
  const { t } = useTranslation()
  const locked = !useOnline()
  const config = useAuthConfig().data
  const methods = useSignInMethods().data
  const hasPassword = methods?.password ?? true
  return (
    <SettingsPage title={t('settings.account')} offline={locked}>
      <div className="mb-4 flex flex-col divide-y divide-line border-y border-line">
        <NameRow locked={locked} />
        {(config?.passwordLoginEnabled ?? true) ? (
          <PasswordRow hasPassword={hasPassword} locked={locked} />
        ) : null}
      </div>
      {config?.ssoName && methods ? (
        <Section title={config.ssoName}>
          <SSOSettings linked={methods.sso} locked={locked} />
        </Section>
      ) : null}
      <Sessions locked={locked} />
      <DeleteAccount hasPassword={hasPassword} locked={locked} />
    </SettingsPage>
  )
}
