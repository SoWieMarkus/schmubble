import { Canvas, useFrame, useThree } from '@react-three/fiber'
import { type ReactNode, useEffect, useMemo, useRef, useState } from 'react'
import type { Group } from 'three'

import { Tile3D } from './Tile3D'
import { loadTileFonts } from './textures'

/** Seconds of the whole show; Bingo.tsx unmounts after DURATION. */
export const BINGO_3D_SECONDS = 4.6
const GAP = 1.12
const STAGGER = 0.09
const FLY = 0.85
const BURST_AT = 3.6

export interface BingoTile {
  id: string
  letter: string
  score?: number
}

interface Motion {
  // Where the tile comes from.
  fx: number
  fy: number
  fz: number
  spin: number
  // Burst velocity and spin.
  vx: number
  vy: number
  vz: number
  vr: number
}

const easeOutBack = (x: number) => {
  // A small overshoot: the tiles travel far, so even this settles visibly.
  const c = 0.5
  return 1 + (c + 1) * (x - 1) ** 3 + c * (x - 1) ** 2
}
const easeOutCubic = (x: number) => 1 - (1 - x) ** 3
const clamp01 = (x: number) => Math.min(1, Math.max(0, x))

function Tiles({ tiles }: { tiles: BingoTile[] }) {
  const { viewport } = useThree()
  const refs = useRef<(Group | null)[]>([])
  const n = tiles.length
  // Narrow screens shrink the row so all seven tiles fit.
  const scale = Math.min(1, (viewport.width * 0.9) / (n * GAP))
  const rowY = 0.9 * scale

  const motion = useMemo<Motion[]>(
    () =>
      tiles.map((_, i) => {
        const side = i - (n - 1) / 2
        return {
          fx: side * 2.4,
          fy: -viewport.height / 2 - 1.5 - (i % 3) * 0.6,
          fz: 4 - (i % 2) * 2,
          spin: (i % 2 ? 1 : -1) * Math.PI * 2,
          vx: side * 2.2 + (i % 2 ? 0.6 : -0.6),
          vy: 4 + (i % 3) * 1.2,
          vz: 3 + (i % 4),
          vr: (i % 2 ? 1 : -1) * (5 + (i % 3)),
        }
      }),
    [tiles, n, viewport.height],
  )

  useFrame(({ clock }) => {
    const t = clock.getElapsedTime()
    motion.forEach((m, i) => {
      const g = refs.current[i]
      if (!g) return
      const tx = (i - (n - 1) / 2) * GAP * scale
      const local = t - i * STAGGER
      if (local < 0) {
        g.visible = false
        return
      }
      g.visible = true

      if (t < BURST_AT) {
        // Fly in face down, flip over while landing, then sway gently. The
        // sway fades in after landing so it starts without a jolt.
        const p = clamp01(local / FLY)
        const e = easeOutBack(p)
        const sway = clamp01((local - FLY) / 0.6)
        const wave = Math.sin((local - FLY) * 3.5 - i * 0.6) * 0.06 * scale * sway
        g.position.set(m.fx + (tx - m.fx) * e, m.fy + (rowY - m.fy) * e + wave, m.fz * (1 - e))
        g.rotation.set(
          m.spin * (1 - easeOutCubic(p)),
          Math.PI * (1 - easeOutCubic(clamp01((local - 0.2) / (FLY - 0.2)))),
          wave * 0.5,
        )
        g.scale.setScalar(scale)
        return
      }

      // Burst: everything flies apart towards the viewer under gravity.
      const b = t - BURST_AT - i * 0.03
      if (b < 0) return
      g.position.set(tx + m.vx * b, rowY + m.vy * b - 9 * b * b, m.vz * b)
      g.rotation.set(m.vr * b, m.vr * 0.7 * b, m.vr * 0.3 * b)
    })
  })

  return (
    <>
      {tiles.map((tile, i) => (
        <Tile3D
          key={tile.id}
          ref={(el) => {
            refs.current[i] = el
          }}
          letter={tile.letter}
          score={tile.score}
          visible={false}
        />
      ))}
    </>
  )
}

/**
 * The tiles of a bingo tumble in, flip over and burst apart. children (the
 * bingo badge) show once the scene is ready, so both start together.
 */
export default function BingoBurst({
  tiles,
  children,
}: {
  tiles: BingoTile[]
  children?: ReactNode
}) {
  const [ready, setReady] = useState(false)
  useEffect(() => {
    let alive = true
    void loadTileFonts().then(() => {
      if (alive) setReady(true)
    })
    return () => {
      alive = false
    }
  }, [])
  if (!ready) return null
  return (
    <>
      <div className="pointer-events-none fixed inset-0 z-40" aria-hidden>
        <Canvas
          flat
          dpr={[1, 1.5]}
          camera={{ position: [0, 0, 12], fov: 45 }}
          gl={{ antialias: true, alpha: true, powerPreference: 'low-power' }}
        >
          <ambientLight intensity={1} />
          <directionalLight position={[3, 5, 6]} intensity={2.2} />
          <Tiles tiles={tiles} />
        </Canvas>
      </div>
      {children}
    </>
  )
}
