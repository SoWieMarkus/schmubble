import { Canvas, useFrame } from '@react-three/fiber'
import { type RefObject, useEffect, useRef, useState } from 'react'
import { type Group, PerspectiveCamera } from 'three'

import { CELL, cellCenter } from '@/game/geometry'
import type { View } from '@/game/usePanZoom'

import { Tile3D } from './Tile3D'
import { loadTileFonts } from './textures'

/** Vertical field of view; the camera distance follows from it. */
const FOV = 30
/** Seconds between the tiles of one move. */
const STAGGER = 0.09
/** Each tile drops onto its cell, rests skin up, then flips with a hop. */
const DROP = 0.5
const REST = 0.3
const FLIP = 0.45
/** How long the canvas fades out while the board tiles fade in. */
const FADE_MS = 200

export interface PlacedTile {
  id: string
  row: number
  col: number
  letter: string
  score?: number
}

const easeOutBack = (x: number) => {
  const c = 1.2
  return 1 + (c + 1) * (x - 1) ** 3 + c * (x - 1) ** 2
}
const easeOutCubic = (x: number) => 1 - (1 - x) ** 3
const easeInOutCubic = (x: number) => (x < 0.5 ? 4 * x ** 3 : 1 - (-2 * x + 2) ** 3 / 2)
const clamp01 = (x: number) => Math.min(1, Math.max(0, x))

/**
 * Puts the camera so that the plane z = 0 maps one unit to one CSS pixel,
 * origin in the middle of the canvas. Tiles lying on that plane line up
 * with the cells of the board below.
 */
function PixelCamera() {
  useFrame(({ camera, size }) => {
    if (!(camera instanceof PerspectiveCamera)) return
    const distance = size.height / 2 / Math.tan((FOV * Math.PI) / 360)
    if (camera.position.z === distance) return
    camera.position.set(0, 0, distance)
    camera.near = distance / 20
    camera.far = distance * 4
    camera.updateProjectionMatrix()
  })
  return null
}

function Tiles({
  tiles,
  skin,
  view,
  onLanded,
}: {
  tiles: PlacedTile[]
  skin?: string
  view: RefObject<View>
  onLanded: () => void
}) {
  const refs = useRef<(Group | null)[]>([])
  const landed = useRef(false)
  const end = (tiles.length - 1) * STAGGER + DROP + REST + FLIP

  useFrame(({ clock, size }) => {
    const t = clock.getElapsedTime()
    const v = view.current
    // Edge of a tile on screen; the board can be panned meanwhile.
    const s = CELL * v.scale
    tiles.forEach((tile, i) => {
      const g = refs.current[i]
      if (!g) return
      const local = t - i * STAGGER
      if (local < 0) {
        g.visible = false
        return
      }
      g.visible = true

      const c = cellCenter(tile.row, tile.col)
      const x = v.x + c.x * v.scale - size.width / 2
      const y = size.height / 2 - (v.y + c.y * v.scale)

      // Drop from above, towards the viewer, with the skin up.
      const p = clamp01(local / DROP)
      const fall = 1 - easeOutBack(p)
      const tilt = 1 - easeOutCubic(p)
      // Then flip over to the letter with a little hop.
      const f = clamp01((local - DROP - REST) / FLIP)
      const hop = Math.sin(f * Math.PI) * 0.8 * s

      g.scale.setScalar(s)
      // The upper face lies on z = 0, flush with the board.
      g.position.set(x - 0.25 * s * fall, y + 0.6 * s * fall, -0.1 * s + 3 * s * fall + hop)
      g.rotation.set(-0.5 * tilt, Math.PI * (1 - easeInOutCubic(f)), (i % 2 ? 0.3 : -0.3) * tilt)
    })
    if (!landed.current && t > end) {
      landed.current = true
      onLanded()
    }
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
          skin={skin}
          visible={false}
        />
      ))}
    </>
  )
}

/**
 * The tiles of another player's move fly onto the board in 3D, showing the
 * player's skin, and flip over onto their cells. onLanded fires when they
 * lie still (the board tiles take over), onDone once the canvas faded out.
 */
export default function PlaceBurst({
  tiles,
  skin,
  view,
  onLanded,
  onDone,
}: {
  tiles: PlacedTile[]
  skin?: string
  view: RefObject<View>
  onLanded: () => void
  onDone: () => void
}) {
  const [ready, setReady] = useState(false)
  const [fading, setFading] = useState(false)

  useEffect(() => {
    let alive = true
    void loadTileFonts().then(() => {
      if (alive) setReady(true)
    })
    return () => {
      alive = false
    }
  }, [])

  const done = useRef(onDone)
  useEffect(() => {
    done.current = onDone
  }, [onDone])
  useEffect(() => {
    if (!fading) return undefined
    const id = setTimeout(() => done.current(), FADE_MS)
    return () => clearTimeout(id)
  }, [fading])

  if (!ready) return null
  return (
    <div
      className="pointer-events-none absolute inset-0 z-30 transition-opacity ease-out"
      style={{ opacity: fading ? 0 : 1, transitionDuration: `${FADE_MS}ms` }}
      aria-hidden
    >
      <Canvas
        flat
        dpr={[1, 2]}
        camera={{ fov: FOV, position: [0, 0, 1000] }}
        gl={{ antialias: true, alpha: true, powerPreference: 'low-power' }}
      >
        <PixelCamera />
        <ambientLight intensity={1} />
        <directionalLight position={[-0.4, 0.6, 1]} intensity={2.2} />
        <Tiles
          tiles={tiles}
          skin={skin}
          view={view}
          onLanded={() => {
            onLanded()
            setFading(true)
          }}
        />
      </Canvas>
    </div>
  )
}
