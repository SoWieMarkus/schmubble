import { QueryClient, QueryClientProvider } from '@tanstack/react-query'
import { fireEvent, render, screen, waitFor, within } from '@testing-library/react'
import { MemoryRouter } from 'react-router'
import { afterEach, beforeAll, beforeEach, expect, it, vi } from 'vitest'

import type { BoardPreset, GameMode } from '@/api/types'
import i18n from '@/i18n'

import { NewGameDialog } from './NewGameDialog'

const board = (id: string, mode: GameMode, size: number): BoardPreset => ({
  id,
  mode,
  width: size,
  height: size,
  layout: Array.from({ length: size }, () => '.'.repeat(size)),
})

const answers: Record<string, unknown> = {
  '/boards': {
    items: [
      board('default', 'classic', 15),
      board('diamond', 'classic', 15),
      board('blitz', 'blitz', 11),
      board('marathon', 'marathon', 21),
    ],
  },
  '/bots': { items: [{ id: 'pip', name: 'Pip', level: 'easy', skin: 'default', seasonal: false }] },
  '/languages': { items: [] },
  '/friends': { friends: [], incoming: [], outgoing: [] },
}

const created: unknown[] = []

beforeAll(async () => {
  await i18n.changeLanguage('de')
})

beforeEach(() => {
  created.length = 0
  vi.stubGlobal('matchMedia', () => ({
    matches: false,
    addEventListener: () => undefined,
    removeEventListener: () => undefined,
  }))
  vi.stubGlobal('fetch', (input: RequestInfo | URL, init?: RequestInit) => {
    const url = input instanceof Request ? input.url : input.toString()
    const path = new URL(url, 'http://localhost').pathname.replace('/api/v1', '')
    if (path === '/games') {
      created.push(JSON.parse(typeof init?.body === 'string' ? init.body : '{}'))
      return Promise.resolve(Response.json({ id: 1 }))
    }
    return Promise.resolve(Response.json(answers[path] ?? {}))
  })
})

afterEach(() => vi.unstubAllGlobals())

function show() {
  render(
    <QueryClientProvider client={new QueryClient()}>
      <MemoryRouter>
        <NewGameDialog open onOpenChange={() => undefined} />
      </MemoryRouter>
    </QueryClientProvider>,
  )
}

async function section(title: string) {
  const element = (await screen.findByRole('heading', { name: title })).closest('section')
  if (!element) throw new Error(`no section ${title}`)
  return within(element)
}

it('offers no blitz or marathon among the classic boards', async () => {
  show()
  const boards = await section('Spielbrett')
  expect(boards.getAllByRole('button').map((b) => b.textContent)).toEqual([
    expect.stringContaining('Klassisch'),
    expect.stringContaining('Diamant'),
  ])
})

it('creates the game on the board of the mode and remembers the classic board', async () => {
  show()
  fireEvent.click((await section('Spielbrett')).getByRole('button', { name: /Diamant/ }))
  const mode = await section('Spielmodus')
  fireEvent.click(mode.getByRole('radio', { name: 'Blitz' }))
  expect(screen.queryByRole('heading', { name: 'Spielbrett' })).toBeNull()
  expect(mode.getByRole('radio', { name: 'Blitz' })).toBeChecked()

  fireEvent.click(await screen.findByRole('button', { name: /Pip/ }))
  fireEvent.click(screen.getByRole('button', { name: 'Spiel starten' }))
  await waitFor(() => expect(created).toHaveLength(1))
  expect(created[0]).toMatchObject({ board: 'blitz' })

  fireEvent.click(mode.getByRole('radio', { name: 'Klassisch' }))
  const boards = await section('Spielbrett')
  expect(boards.getByRole('button', { name: /Diamant/ })).toHaveAttribute('aria-pressed', 'true')
})
