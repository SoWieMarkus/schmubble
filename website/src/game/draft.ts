import { useCallback, useEffect, useReducer, useRef } from 'react'

import type { Placement, Tile } from '@/api/types'

import { cellKey } from './geometry'

/**
 * The move a player is putting together: which rack tiles lie on which
 * cells, the order of the rest of the rack and the letters chosen for
 * jokers. Tiles are identified by their index in the rack from the server.
 */
export interface Draft {
  /** Identifies the rack the draft belongs to. A new rack starts over. */
  signature: string
  /** Rack indices still on the rack, in display order. */
  order: number[]
  /** Cell key → placed rack tile. letter is set for jokers once chosen. */
  placed: Record<string, { rack: number; letter: string | null }>
  /** Rack tile chosen by a tap, placed by tapping a cell. */
  selected: number | null
  /** Rack indices just drawn from the bag: they rise into the rack. */
  drawn?: number[]
}

export type DraftAction =
  | { type: 'reset'; rack: Tile[] }
  | { type: 'refill'; from: Tile[]; rack: Tile[] }
  | { type: 'place'; rack: number; key: string }
  | { type: 'move'; from: string; to: string }
  | { type: 'return'; key: string; index?: number }
  | { type: 'reorder'; rack: number; index: number }
  | { type: 'recall' }
  | { type: 'shuffle' }
  | { type: 'joker'; key: string; letter: string }
  | { type: 'select'; rack: number | null }
  | { type: 'drop'; keys: string[] }
  | { type: 'lay'; rack: Tile[]; placements: Placement[] }

export function rackSignature(rack: Tile[]): string {
  return rack.map((t) => (t.isJoker ? '*' : t.letter)).join('')
}

export function emptyDraft(rack: Tile[]): Draft {
  return {
    signature: rackSignature(rack),
    order: rack.map((_, i) => i),
    placed: {},
    selected: null,
  }
}

function sameTile(a: Tile, b: Tile): boolean {
  return a.isJoker === b.isJoker && (a.isJoker || a.letter === b.letter)
}

/**
 * The draft for a new rack after a move or an exchange. Tiles that stayed
 * on the rack ([from] is the old one) keep their order; the tiles drawn from
 * the bag come at the end and are listed in drawn.
 */
export function refillDraft(state: Draft, from: Tile[], rack: Tile[]): Draft {
  const pool = rack.map((tile, index) => ({ tile, index }))
  const kept: number[] = []
  for (const i of state.order) {
    const old = from[i]
    if (!old) continue
    const at = pool.findIndex(({ tile }) => sameTile(tile, old))
    const match = pool[at]
    if (!match) continue
    kept.push(match.index)
    pool.splice(at, 1)
  }
  const drawn = pool.map(({ index }) => index)
  return {
    signature: rackSignature(rack),
    order: [...kept, ...drawn],
    placed: {},
    selected: null,
    drawn,
  }
}

function insertAt(list: number[], value: number, index: number | undefined): number[] {
  const without = list.filter((v) => v !== value)
  const at = index === undefined ? without.length : Math.max(0, Math.min(index, without.length))
  return [...without.slice(0, at), value, ...without.slice(at)]
}

/**
 * A saved move laid out on the board again with the tiles of the rack, to
 * look at it or play it once more. Null when the rack lacks a tile of it.
 */
export function layDraft(state: Draft, rack: Tile[], placements: Placement[]): Draft | null {
  const placed: Draft['placed'] = {}
  const used = new Set<number>()
  for (const p of placements) {
    const index = rack.findIndex(
      (tile, i) =>
        !used.has(i) &&
        (p.isJoker
          ? tile.isJoker
          : !tile.isJoker && tile.letter.toLowerCase() === p.letter.toLowerCase()),
    )
    if (index < 0) return null
    used.add(index)
    placed[cellKey(p.row, p.column)] = { rack: index, letter: p.isJoker ? p.letter : null }
  }
  // The rest of the rack keeps its order.
  const order = [...state.order, ...Object.values(state.placed).map((x) => x.rack)].filter(
    (i) => !used.has(i),
  )
  return { ...state, order, placed, selected: null, drawn: undefined }
}

export function draftReducer(state: Draft, action: DraftAction): Draft {
  switch (action.type) {
    case 'reset':
      return emptyDraft(action.rack)
    case 'refill':
      return refillDraft(state, action.from, action.rack)
    case 'place': {
      if (state.placed[action.key]) return state
      return {
        ...state,
        // A drawn tile that comes back to the rack later does not rise again.
        drawn: undefined,
        order: state.order.filter((i) => i !== action.rack),
        placed: { ...state.placed, [action.key]: { rack: action.rack, letter: null } },
        selected: null,
      }
    }
    case 'move': {
      const tile = state.placed[action.from]
      if (!tile || action.from === action.to) return state
      const other = state.placed[action.to]
      const placed = { ...state.placed }
      delete placed[action.from]
      placed[action.to] = tile
      // Dropped onto another draft tile: the two swap their cells.
      if (other) placed[action.from] = other
      return { ...state, placed }
    }
    case 'return': {
      const tile = state.placed[action.key]
      if (!tile) return state
      const placed = { ...state.placed }
      delete placed[action.key]
      return { ...state, placed, order: insertAt(state.order, tile.rack, action.index) }
    }
    case 'reorder':
      return { ...state, order: insertAt(state.order, action.rack, action.index) }
    case 'recall': {
      const back = Object.values(state.placed).map((p) => p.rack)
      return { ...state, placed: {}, order: [...state.order, ...back], selected: null }
    }
    case 'shuffle': {
      const order = [...state.order]
      for (let i = order.length - 1; i > 0; i--) {
        const j = Math.floor(Math.random() * (i + 1))
        const a = order[i]
        const b = order[j]
        if (a === undefined || b === undefined) continue
        order[i] = b
        order[j] = a
      }
      return { ...state, order, selected: null }
    }
    case 'joker': {
      const tile = state.placed[action.key]
      if (!tile) return state
      return {
        ...state,
        placed: { ...state.placed, [action.key]: { ...tile, letter: action.letter } },
      }
    }
    case 'select':
      return { ...state, selected: action.rack }
    case 'lay':
      return layDraft(state, action.rack, action.placements) ?? state
    case 'drop': {
      // Cells taken by a move of somebody else: those tiles go back.
      let next = state
      for (const key of action.keys) next = draftReducer(next, { type: 'return', key })
      return next
    }
  }
  return state
}

function isDraft(value: unknown): value is Draft {
  if (typeof value !== 'object' || value === null) return false
  const signature: unknown = Reflect.get(value, 'signature')
  const order: unknown = Reflect.get(value, 'order')
  const placed: unknown = Reflect.get(value, 'placed')
  return (
    typeof signature === 'string' &&
    Array.isArray(order) &&
    order.every((v) => typeof v === 'number') &&
    typeof placed === 'object' &&
    placed !== null
  )
}

function storageKey(id: number | string) {
  return `draft:${id}`
}

function load(gameId: number | string, rack: Tile[]): Draft {
  try {
    const raw = localStorage.getItem(storageKey(gameId))
    if (raw) {
      const saved: unknown = JSON.parse(raw)
      if (isDraft(saved) && saved.signature === rackSignature(rack))
        return { ...saved, selected: null, drawn: undefined }
    }
  } catch {
    // Unreadable or blocked storage: start fresh.
  }
  return emptyDraft(rack)
}

/**
 * The draft of a game or level, restored from and saved to localStorage so a
 * half built move survives reloads. A new rack keeps the order of the tiles
 * that stayed and adds the drawn ones at the end.
 */
export function useDraft(gameId: number | string, rack: Tile[]) {
  const [draft, dispatch] = useReducer(draftReducer, undefined, () => load(gameId, rack))
  const signature = rackSignature(rack)
  // The rack the draft was made for, to tell kept tiles from drawn ones.
  const draftRack = useRef(rack)

  useEffect(() => {
    if (draft.signature === signature) draftRack.current = rack
    else dispatch({ type: 'refill', from: draftRack.current, rack })
  }, [draft.signature, signature, rack])

  useEffect(() => {
    try {
      if (Object.keys(draft.placed).length === 0 && draft.order.every((v, i) => v === i)) {
        localStorage.removeItem(storageKey(gameId))
      } else {
        localStorage.setItem(storageKey(gameId), JSON.stringify(draft))
      }
    } catch {
      // Not saved, the draft still works for this visit.
    }
  }, [draft, gameId])

  const clear = useCallback(() => dispatch({ type: 'reset', rack }), [rack])
  return { draft, dispatch, clear }
}
