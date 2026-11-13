import { RoundedBox } from '@react-three/drei'
import { type ThreeElements } from '@react-three/fiber'
import { forwardRef, useMemo } from 'react'
import { type Group, MeshPhysicalMaterial, type Texture } from 'three'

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

const materials = new Map<string, MeshPhysicalMaterial>()

/**
 * The body of a tile: wood in front, the skin on the back half. The back
 * face shows the whole skin image; the four edges continue it up to the
 * middle of the tile's thickness, as if the tile was dipped into the skin.
 * Materials are shared per wood colour and skin, tile rains reuse them.
 */
function bodyMaterial(wood: string, back: Texture): MeshPhysicalMaterial {
  const key = `${wood}|${back.uuid}`
  const cached = materials.get(key)
  if (cached) return cached

  const material = new MeshPhysicalMaterial({
    color: wood,
    roughness: 0.55,
    clearcoat: 0.35,
    clearcoatRoughness: 0.4,
  })
  material.onBeforeCompile = (shader) => {
    shader.uniforms.uSkin = { value: back }
    shader.vertexShader = shader.vertexShader
      .replace(
        '#include <common>',
        '#include <common>\nvarying vec3 vTilePos;\nvarying vec3 vTileNormal;',
      )
      .replace(
        '#include <begin_vertex>',
        '#include <begin_vertex>\nvTilePos = position;\nvTileNormal = normal;',
      )
    shader.fragmentShader = shader.fragmentShader
      .replace(
        '#include <common>',
        '#include <common>\nuniform sampler2D uSkin;\nvarying vec3 vTilePos;\nvarying vec3 vTileNormal;',
      )
      .replace(
        '#include <map_fragment>',
        `#include <map_fragment>
        if (vTilePos.z < 0.0) {
          // Seen from behind, local x runs right to left.
          vec2 uv = vec2(0.5 - vTilePos.x, 0.5 + vTilePos.y) / ${TILE.toFixed(1)};
          // Distance from the back face, the edges continue the image.
          float rise = (vTilePos.z + ${(DEPTH / 2).toFixed(2)}) / ${TILE.toFixed(1)};
          vec3 n = abs(vTileNormal);
          if (n.x > n.z && n.x >= n.y) uv.x -= sign(vTilePos.x) * rise;
          else if (n.y > n.z) uv.y += sign(vTilePos.y) * rise;
          diffuseColor.rgb = texture2D(uSkin, uv).rgb;
        }`,
      )
  }
  material.customProgramCacheKey = () => 'tile-body-skin'
  materials.set(key, material)
  return material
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
  const wood = useMemo(() => cssColor('--tile', '#f3e3c3'), [])
  const body = useMemo(() => bodyMaterial(wood, backTexture(skin)), [wood, skin])

  return (
    <group ref={ref} {...group}>
      <RoundedBox
        args={[TILE, TILE, DEPTH]}
        radius={0.08}
        smoothness={4}
        material={body}
        castShadow
      />
      <mesh position={[0, 0, DEPTH / 2 + 0.002]}>
        <planeGeometry args={[TILE * 0.9, TILE * 0.9]} />
        <meshStandardMaterial map={face} transparent roughness={0.6} />
      </mesh>
    </group>
  )
})
