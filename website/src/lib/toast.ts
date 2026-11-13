import { toast } from 'sonner'

import { errorMessage } from '@/i18n'

/** Shows a failed request as an error toast in the UI language. */
export function showError(err: unknown) {
  toast.error(errorMessage(err))
}
