import { RoundedBox } from '@react-three/drei'
import { type ThreeElements } from '@react-three/fiber'
import { forwardRef, useMemo } from 'react'
import type { Group } from 'three'

import { backTexture, cssColor, letterTexture } from './textures'

/** Edge length of a tile; its thickness is a fifth of that. */
export const TILE = 1
const DEPTH = 0.2

type Props = ThreeElements['group'] & {
  letter: string
  score?: number
  /** Design of the back, see backTexture. */
  skin?: string
}

/**
 * A wooden tile in 3D: rounded body, letter on the front, the skin on the
 * back. One unit wide, centered on its group.
 */
export const Tile3D = forwardRef<Group, Props>(function Tile3D(
  { letter, score, skin = 'default', ...group },
  ref,
) {
  const face = useMemo(() => letterTexture(letter, score), [letter, score])
  const back = useMemo(() => backTexture(skin), [skin])
  const wood = useMemo(() => cssColor('--tile', '#f3e3c3'), [])

  return (
    <group ref={ref} {...group}>
      <RoundedBox args={[TILE, TILE, DEPTH]} radius={0.08} smoothness={4} castShadow>
        <meshPhysicalMaterial
          color={wood}
          roughness={0.55}
          clearcoat={0.35}
          clearcoatRoughness={0.4}
        />
      </RoundedBox>
      <mesh position={[0, 0, DEPTH / 2 + 0.002]}>
        <planeGeometry args={[TILE * 0.9, TILE * 0.9]} />
        <meshStandardMaterial map={face} transparent roughness={0.6} />
      </mesh>
      <mesh position={[0, 0, -DEPTH / 2 - 0.002]} rotation={[0, Math.PI, 0]}>
        <planeGeometry args={[TILE * 0.86, TILE * 0.86]} />
        <meshStandardMaterial map={back} roughness={0.5} />
      </mesh>
    </group>
  )
})
