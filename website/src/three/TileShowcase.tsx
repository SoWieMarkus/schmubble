import { OrbitControls } from '@react-three/drei'
import { Canvas } from '@react-three/fiber'
import { useEffect, useState } from 'react'

import { Tile3D } from './Tile3D'
import { loadTileFonts } from './textures'

/**
 * One tile that slowly turns and can be spun with the finger, showing front
 * and back. This is where tile skins will be previewed.
 */
export default function TileShowcase({
  letter,
  score,
  skin = 'default',
}: {
  letter: string
  score?: number
  skin?: string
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
      camera={{ position: [0, 0.3, 3.2], fov: 32 }}
      gl={{ antialias: true, alpha: true, powerPreference: 'low-power' }}
      className="touch-none"
    >
      <ambientLight intensity={0.9} />
      <directionalLight position={[2, 3, 4]} intensity={2.3} />
      <directionalLight position={[-3, -1, -3]} intensity={0.9} />
      <Tile3D letter={letter} score={score} skin={skin} />
      <OrbitControls enableZoom={false} enablePan={false} autoRotate autoRotateSpeed={2.2} />
    </Canvas>
  )
}
