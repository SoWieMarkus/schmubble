import { Canvas, useFrame, useThree } from '@react-three/fiber'
import { useEffect, useMemo, useRef, useState } from 'react'
import type { Group } from 'three'

import { Tile3D } from './Tile3D'
import { loadTileFonts } from './textures'

const SPACING = 1.12
const FOV = 30

interface Body {
  y: number
  vy: number
  spin: number
  vspin: number
  delay: number
}

/** Moves the camera back far enough that the whole word fits the canvas. */
function FitCamera({ width }: { width: number }) {
  const { camera, size } = useThree()
  useEffect(() => {
    const aspect = size.width / Math.max(size.height, 1)
    const halfFov = (FOV * Math.PI) / 360
    const fitWidth = width / 2 / Math.tan(halfFov) / aspect
    // Room for a tile and its gentle bob, falling tiles may be cut off.
    const fitHeight = 0.8 / Math.tan(halfFov)
    camera.position.set(0, 0, Math.max(fitWidth, fitHeight) * 1.08)
    camera.updateProjectionMatrix()
  }, [camera, size.width, size.height, width])
  return null
}

function Word({ word, scores }: { word: string; scores: Record<string, number> }) {
  const letters = useMemo(
    () =>
      Array.from(word.toUpperCase()).map((letter, position) => ({
        letter,
        id: `${position}:${letter}`,
      })),
    [word],
  )
  const group = useRef<Group>(null)
  const tiles = useRef<(Group | null)[]>([])
  // Every tile drops from above with its own delay and spin, then settles.
  const bodies = useRef<Body[]>(
    letters.map((_, i) => ({
      y: 5 + i * 0.35,
      vy: 0,
      spin: (i % 2 === 0 ? 1 : -1) * (1.2 + (i % 3) * 0.5),
      vspin: 0,
      delay: 0.15 + i * 0.09,
    })),
  )

  useFrame(({ clock, pointer }, delta) => {
    const dt = Math.min(delta, 1 / 30)
    const t = clock.getElapsedTime()
    bodies.current.forEach((b, i) => {
      const tile = tiles.current[i]
      if (!tile || t < b.delay) {
        if (tile) tile.visible = false
        return
      }
      tile.visible = true
      // Damped springs towards the resting place and an upright tile.
      b.vy += (-b.y * 38 - b.vy * 7.5) * dt
      b.y += b.vy * dt
      b.vspin += (-b.spin * 30 - b.vspin * 6) * dt
      b.spin += b.vspin * dt
      const bob = Math.sin(t * 1.3 + i * 0.7) * 0.05
      tile.position.y = b.y + bob
      tile.rotation.z = b.spin * 0.6 + Math.sin(t * 0.9 + i) * 0.03
      tile.rotation.x = b.spin * 0.4
    })
    const g = group.current
    if (g) {
      g.rotation.y += (pointer.x * 0.35 - g.rotation.y) * Math.min(1, dt * 3)
      g.rotation.x += (-pointer.y * 0.25 - g.rotation.x) * Math.min(1, dt * 3)
    }
  })

  return (
    <group ref={group}>
      {letters.map(({ letter: l, id }, i) => (
        <Tile3D
          key={id}
          ref={(el) => {
            tiles.current[i] = el
          }}
          letter={l}
          score={scores[l]}
          position={[(i - (letters.length - 1) / 2) * SPACING, 5, 0]}
          visible={false}
        />
      ))}
    </group>
  )
}

/** The name of the game as falling 3D tiles, for the landing page. */
export default function TileHero({
  word,
  scores,
}: {
  word: string
  scores: Record<string, number>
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
    <Canvas
      flat
      dpr={[1, 2]}
      camera={{ position: [0, 0, 14], fov: FOV }}
      gl={{ antialias: true, alpha: true, powerPreference: 'low-power' }}
      aria-hidden
    >
      <FitCamera width={word.length * SPACING} />
      <ambientLight intensity={0.9} />
      <directionalLight position={[3, 4, 6]} intensity={2.4} />
      <directionalLight position={[-4, -2, 3]} intensity={0.5} color="#ffe6c4" />
      <Word word={word} scores={scores} />
    </Canvas>
  )
}
