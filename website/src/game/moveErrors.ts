import type { useTranslation } from 'react-i18next'

import { ApiError } from '@/api/client'
import type { Preview } from '@/api/types'
import { errorMessage } from '@/i18n'
import type en from '@/i18n/en'

type TFn = ReturnType<typeof useTranslation>['t']
type MoveErrorCode = Exclude<keyof typeof en.game.moveErrors, 'not_connected_first' | 'chooseJoker'>

const moveErrorCodes = new Set<string>([
  'no_tiles',
  'too_many_tiles',
  'unknown_letter',
  'tile_not_in_rack',
  'outside_board',
  'cell_occupied',
  'duplicate_cell',
  'not_in_line',
  'not_contiguous',
  'not_connected',
  'word_too_short',
  'invalid_word',
  'invalid_joker',
  'invalid_placement',
])

function isMoveErrorCode(code: string | undefined): code is MoveErrorCode {
  return code !== undefined && moveErrorCodes.has(code)
}

/** Text for a rejected move: placement codes have their own texts. */
export function moveError(err: unknown, t: TFn): string {
  if (err instanceof ApiError && err.status === 422 && isMoveErrorCode(err.code)) {
    return t(`game.moveErrors.${err.code}`, { word: '' })
  }
  return errorMessage(err)
}

/** The words and scores of a legal draft, or why it is not legal. */
export function previewText(p: Preview, t: TFn, firstMove: boolean): string {
  if (p.valid) return p.words.map((w) => `${w.word} ${w.score}`).join(' · ')
  const code = p.error?.code
  if (code === 'not_connected' && firstMove) return t('game.moveErrors.not_connected_first')
  if (code === 'invalid_word')
    return t('game.moveErrors.invalid_word', { word: p.error?.word ?? '' })
  return isMoveErrorCode(code)
    ? t(`game.moveErrors.${code}`, { word: '' })
    : t('game.moveErrors.invalid_placement')
}
