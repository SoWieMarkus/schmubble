import { Search, UserMinus, Users } from 'lucide-react'
import { type ReactNode, useState } from 'react'
import { useTranslation } from 'react-i18next'
import { Link } from 'react-router'
import { toast } from 'sonner'

import { useFriends, useRemoveFriend, useUserSearch } from '@/api/hooks'
import type { UserSummary } from '@/api/types'
import { UserAvatar } from '@/components/Avatar'
import { ResponsiveDialog } from '@/components/Dialog'
import { RelationAction } from '@/components/RelationAction'
import {
  Button,
  EmptyState,
  IconButton,
  Input,
  PageTitle,
  SectionTitle,
  Spinner,
} from '@/components/ui'
import { errorMessage } from '@/i18n'
import { useDebounced } from '@/lib/hooks'

function UserRow({
  user,
  online,
  children,
}: {
  user: UserSummary
  online?: boolean
  children?: ReactNode
}) {
  return (
    <li className="flex items-center gap-3 rounded-lg px-2 py-2">
      <Link to={`/u/${user.username}`} className="flex min-w-0 flex-1 items-center gap-3">
        <UserAvatar user={user} online={online} />
        <span className="min-w-0">
          <span className="block truncate font-medium">{user.displayName}</span>
          <span className="block truncate text-sm text-fg-muted">@{user.username}</span>
        </span>
      </Link>
      {children}
    </li>
  )
}

function UserSearch() {
  const { t } = useTranslation()
  const [q, setQ] = useState('')
  const debounced = useDebounced(q, 250)
  const results = useUserSearch(debounced)
  const active = debounced.trim().length >= 2

  return (
    <section className="mb-8">
      <SectionTitle>{t('friends.search')}</SectionTitle>
      <div className="relative">
        <Search className="pointer-events-none absolute top-1/2 left-3 size-4 -translate-y-1/2 text-fg-subtle" />
        <Input
          type="search"
          value={q}
          onChange={(e) => setQ(e.target.value)}
          placeholder={t('friends.searchPlaceholder')}
          aria-label={t('friends.search')}
          autoCapitalize="none"
          className="pl-9"
        />
      </div>
      {q.trim().length > 0 && !active && (
        <p className="mt-2 text-sm text-fg-subtle">{t('friends.searchHint')}</p>
      )}
      {active && (
        <div className="mt-2 rounded-lg border border-line bg-surface p-1">
          {results.isPending ? (
            <Spinner className="mx-auto my-4" />
          ) : results.data?.length === 0 ? (
            <p className="p-4 text-center text-sm text-fg-muted">{t('friends.noResults')}</p>
          ) : (
            <ul>
              {(results.data ?? []).map((p) => (
                <UserRow key={p.id} user={p}>
                  <RelationAction user={p} relation={p.relation} />
                </UserRow>
              ))}
            </ul>
          )}
        </div>
      )}
    </section>
  )
}

function RemoveFriend({ user }: { user: UserSummary }) {
  const { t } = useTranslation()
  const [open, setOpen] = useState(false)
  const remove = useRemoveFriend()
  return (
    <>
      <IconButton label={t('friends.remove')} onClick={() => setOpen(true)}>
        <UserMinus className="size-4" />
      </IconButton>
      <ResponsiveDialog
        open={open}
        onOpenChange={setOpen}
        title={t('friends.remove')}
        description={t('friends.removeConfirm', { name: user.displayName })}
        footer={
          <div className="flex justify-end gap-2">
            <Button variant="secondary" onClick={() => setOpen(false)}>
              {t('common.cancel')}
            </Button>
            <Button
              variant="danger"
              loading={remove.isPending}
              onClick={() =>
                remove.mutate(user.id, {
                  onSuccess: () => setOpen(false),
                  onError: (err) => toast.error(errorMessage(err)),
                })
              }
            >
              {t('friends.remove')}
            </Button>
          </div>
        }
      >
        <div className="flex items-center gap-3 py-2">
          <UserAvatar user={user} />
          <span className="font-medium">{user.displayName}</span>
        </div>
      </ResponsiveDialog>
    </>
  )
}

export default function Friends() {
  const { t } = useTranslation()
  const friends = useFriends()
  const data = friends.data

  return (
    <>
      <PageTitle>{t('friends.title')}</PageTitle>
      <UserSearch />

      {friends.isPending ? (
        <Spinner className="mx-auto" />
      ) : (
        data && (
          <>
            {data.incoming.length > 0 && (
              <section className="mb-8">
                <SectionTitle count={data.incoming.length}>{t('friends.incoming')}</SectionTitle>
                <ul className="rounded-lg border border-primary/30 bg-surface p-1">
                  {data.incoming.map((r) => (
                    <UserRow key={r.user.id} user={r.user}>
                      <RelationAction user={r.user} relation="incoming" />
                    </UserRow>
                  ))}
                </ul>
              </section>
            )}

            <section className="mb-8">
              <SectionTitle count={data.friends.length}>{t('friends.list')}</SectionTitle>
              {data.friends.length === 0 ? (
                <EmptyState
                  icon={<Users className="size-8 text-fg-subtle" />}
                  title={t('friends.empty')}
                >
                  {t('friends.emptyHint')}
                </EmptyState>
              ) : (
                <ul className="rounded-lg border border-line bg-surface p-1">
                  {data.friends
                    .toSorted((a, b) => Number(b.online) - Number(a.online))
                    .map((f) => (
                      <UserRow key={f.user.id} user={f.user} online={f.online}>
                        <RemoveFriend user={f.user} />
                      </UserRow>
                    ))}
                </ul>
              )}
            </section>

            {data.outgoing.length > 0 && (
              <section className="mb-8">
                <SectionTitle count={data.outgoing.length}>{t('friends.outgoing')}</SectionTitle>
                <ul className="rounded-lg border border-line bg-surface p-1">
                  {data.outgoing.map((r) => (
                    <UserRow key={r.user.id} user={r.user}>
                      <RelationAction user={r.user} relation="outgoing" />
                    </UserRow>
                  ))}
                </ul>
              </section>
            )}
          </>
        )
      )}
    </>
  )
}
