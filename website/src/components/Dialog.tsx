import { X } from 'lucide-react'
import { Dialog as RadixDialog } from 'radix-ui'
import type { ReactNode } from 'react'
import { useTranslation } from 'react-i18next'
import { Drawer } from 'vaul'

import { useIsMobile } from '@/lib/hooks'

import { IconButton } from './ui'

interface Props {
  open: boolean
  onOpenChange: (open: boolean) => void
  title: string
  description?: string
  children: ReactNode
  /** Sticky actions at the bottom, like submit buttons. */
  footer?: ReactNode
}

/**
 * A dialog on larger screens, a bottom sheet that can be swiped away on
 * phones. Content and footer are the same in both.
 */
export function ResponsiveDialog({
  open,
  onOpenChange,
  title,
  description,
  children,
  footer,
}: Props) {
  const isMobile = useIsMobile()
  const { t } = useTranslation()

  if (isMobile) {
    return (
      <Drawer.Root open={open} onOpenChange={onOpenChange} repositionInputs={false}>
        <Drawer.Portal>
          <Drawer.Overlay className="fixed inset-0 z-40 bg-scrim" />
          <Drawer.Content className="fixed inset-x-0 bottom-0 z-50 flex max-h-[92dvh] flex-col rounded-t-2xl bg-surface outline-none">
            <div className="mx-auto mt-3 mb-1 h-1.5 w-10 shrink-0 rounded-full bg-line-strong" />
            <div className="px-5 pt-2 pb-3">
              <Drawer.Title className="font-display text-xl font-semibold">{title}</Drawer.Title>
              {description ? (
                <Drawer.Description className="mt-1 text-sm text-fg-muted">
                  {description}
                </Drawer.Description>
              ) : (
                <Drawer.Description className="sr-only">{title}</Drawer.Description>
              )}
            </div>
            <div className="overflow-y-auto px-5 pb-4">{children}</div>
            {footer && (
              <div className="border-t border-line bg-surface px-5 pt-3 pb-3 safe-bottom">
                {footer}
              </div>
            )}
          </Drawer.Content>
        </Drawer.Portal>
      </Drawer.Root>
    )
  }

  return (
    <RadixDialog.Root open={open} onOpenChange={onOpenChange}>
      <RadixDialog.Portal>
        <RadixDialog.Overlay className="fixed inset-0 z-40 bg-scrim" />
        <RadixDialog.Content className="fixed top-1/2 left-1/2 z-50 flex max-h-[85dvh] w-[min(560px,calc(100vw-32px))] -translate-x-1/2 -translate-y-1/2 flex-col rounded-xl bg-surface shadow-overlay outline-none">
          <div className="flex items-start justify-between gap-4 px-6 pt-5 pb-3">
            <div>
              <RadixDialog.Title className="font-display text-2xl font-semibold">
                {title}
              </RadixDialog.Title>
              {description ? (
                <RadixDialog.Description className="mt-1 text-sm text-fg-muted">
                  {description}
                </RadixDialog.Description>
              ) : (
                <RadixDialog.Description className="sr-only">{title}</RadixDialog.Description>
              )}
            </div>
            <RadixDialog.Close asChild>
              <IconButton label={t('common.close')} className="-mr-2">
                <X className="size-5" />
              </IconButton>
            </RadixDialog.Close>
          </div>
          <div className="overflow-y-auto px-6 pb-5">{children}</div>
          {footer && <div className="border-t border-line px-6 py-4">{footer}</div>}
        </RadixDialog.Content>
      </RadixDialog.Portal>
    </RadixDialog.Root>
  )
}
