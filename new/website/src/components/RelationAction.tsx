import { Check, UserPlus } from 'lucide-react'
import { useTranslation } from 'react-i18next'
import { toast } from 'sonner'

import { useAcceptFriend, useRemoveFriend, useSendFriendRequest } from '@/api/hooks'
import type { Relation, UserSummary } from '@/api/types'
import { showError } from '@/lib/toast'

import { Badge, Button } from './ui'

/** The friendship button that fits how I relate to user. */
export function RelationAction({ user, relation }: { user: UserSummary; relation: Relation }) {
  const { t } = useTranslation()
  const send = useSendFriendRequest()
  const accept = useAcceptFriend()
  const remove = useRemoveFriend()

  switch (relation) {
    case 'self':
      return null
    case 'friends':
      return (
        <Badge tone="primary">
          <Check className="mr-1 size-3.5" />
          {t('profile.relation.friends')}
        </Badge>
      )
    case 'outgoing':
      return (
        <Button
          size="sm"
          variant="secondary"
          loading={remove.isPending}
          onClick={() => remove.mutate(user.id, { onError: showError })}
        >
          {t('friends.withdraw')}
        </Button>
      )
    case 'incoming':
      return (
        <div className="flex gap-2">
          <Button
            size="sm"
            variant="secondary"
            loading={remove.isPending}
            onClick={() => remove.mutate(user.id, { onError: showError })}
          >
            {t('friends.decline')}
          </Button>
          <Button
            size="sm"
            loading={accept.isPending}
            onClick={() =>
              accept.mutate(user.id, {
                onError: showError,
                onSuccess: () => toast.success(t('friends.nowFriends', { name: user.displayName })),
              })
            }
          >
            {t('friends.accept')}
          </Button>
        </div>
      )
    case 'none':
      return (
        <Button
          size="sm"
          loading={send.isPending}
          onClick={() =>
            send.mutate(user.username, {
              onError: showError,
              onSuccess: (r) =>
                toast.success(
                  r.relation === 'friends'
                    ? t('friends.nowFriends', { name: user.displayName })
                    : t('friends.requestSent', { name: user.displayName }),
                ),
            })
          }
        >
          <UserPlus className="size-4" />
          {t('friends.add')}
        </Button>
      )
  }
  return null
}
