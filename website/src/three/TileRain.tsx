import { Canvas, useFrame, useThree } from '@react-three/fiber'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { Group } from 'three'

import { Tile3D } from './Tile3D'
import { loadTileFonts } from './textures'

const COUNT = 34
const DURATION = 5.5

interface Drop {
  id: string
  x: number
  y: number
  z: number
  vy: number
  rx: number
  ry: number
  vr: number
  delay: number
  letter: string
}

/** Small deterministic random generator, so the rain is the same each render. */
function random(seed: number) {
  let s = seed
  return () => {
    s = (s * 1664525 + 1013904223) % 4294967296
    return s / 4294967296
  }
}

function Drops({ letters, onDone }: { letters: string[]; onDone: () => void }) {
  const { viewport } = useThree()
  const refs = useRef<(Group | null)[]>([])
  // The simulation state lives in a ref: useFrame mutates it every frame.
  const drops = useRef<Drop[]>([])
  const start = useMemo<Drop[]>(() => {
    const r = random(7)
    return Array.from({ length: COUNT }, (_, i) => ({
      id: `drop-${i}`,
      x: (r() - 0.5) * viewport.width * 1.1,
      y: viewport.height / 2 + 1 + r() * 3,
      z: (r() - 0.5) * 3,
      vy: -1 - r() * 2,
      rx: r() * Math.PI,
      ry: r() * Math.PI,
      vr: (r() - 0.5) * 6,
      delay: r() * 1.6,
      letter: letters[i % letters.length] ?? 'S',
    }))
  }, [letters, viewport.width, viewport.height])
  useEffect(() => {
    drops.current = start.map((d) => ({ ...d }))
  }, [start])
  const finished = useRef(false)

  useFrame(({ clock }, delta) => {
    const dt = Math.min(delta, 1 / 30)
    const t = clock.getElapsedTime()
    drops.current.forEach((d, i) => {
      const g = refs.current[i]
      if (!g) return
      if (t < d.delay) {
        g.visible = false
        return
      }
      g.visible = true
      d.vy -= 6.5 * dt
      d.y += d.vy * dt
      d.rx += d.vr * dt
      d.ry += d.vr * 0.7 * dt
      g.position.set(d.x, d.y, d.z)
      g.rotation.set(d.rx, d.ry, 0)
    })
    if (t > DURATION && !finished.current) {
      finished.current = true
      onDone()
    }
  })

  return (
    <>
      {start.map((d, i) => (
        <Tile3D
          key={d.id}
          ref={(el) => {
            refs.current[i] = el
          }}
          letter={d.letter}
          visible={false}
          scale={0.8}
        />
      ))}
    </>
  )
}

/** Tiles raining over the screen to celebrate a won game. */
export default function TileRain({ letters, onDone }: { letters: string[]; onDone: () => void }) {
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
    <div className="pointer-events-none fixed inset-0 z-40" aria-hidden>
      <Canvas
        flat
        dpr={[1, 1.5]}
        camera={{ position: [0, 0, 12], fov: 45 }}
        gl={{ antialias: true, alpha: true, powerPreference: 'low-power' }}
      >
        <ambientLight intensity={1} />
        <directionalLight position={[3, 5, 6]} intensity={2.2} />
        <Drops letters={letters} onDone={onDone} />
      </Canvas>
    </div>
  )
}
