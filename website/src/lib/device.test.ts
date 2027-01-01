import { expect, it } from 'vitest'

import { deviceName } from './device'

it('names browser and system instead of the user agent', () => {
  expect(deviceName('Mozilla/5.0 (Macintosh; Intel Mac OS X 10.15; rv:140.0) Firefox/140.0')).toBe(
    'Firefox, Mac',
  )
  expect(
    deviceName(
      'Mozilla/5.0 (Windows NT 10.0) AppleWebKit/537.36 Chrome/140.0 Safari/537.36 Edg/140',
    ),
  ).toBe('Edge, Windows')
  expect(deviceName('ktor-client')).toBe('Schmubble')
  expect(deviceName('Old phone')).toBe('Old phone')
  expect(deviceName('')).toBe('')
})
