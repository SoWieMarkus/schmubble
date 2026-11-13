import { useTranslation } from 'react-i18next'

import { locales, setLocale } from '@/i18n'
import { cn } from '@/lib/cn'

/** Compact de/en toggle for pages without an account. */
export function LanguageSwitch({ className }: { className?: string }) {
  const { i18n } = useTranslation()
  return (
    <div className={cn('inline-flex rounded-md border border-line bg-surface p-0.5', className)}>
      {locales.map((l) => (
        <button
          key={l}
          type="button"
          onClick={() => setLocale(l)}
          aria-pressed={i18n.language === l}
          className={cn(
            'h-7 cursor-pointer rounded px-2.5 text-xs font-semibold uppercase transition-colors',
            i18n.language === l ? 'bg-surface-2 text-fg' : 'text-fg-subtle hover:text-fg',
          )}
        >
          {l}
        </button>
      ))}
    </div>
  )
}
