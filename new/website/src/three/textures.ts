import { CanvasTexture, SRGBColorSpace } from 'three'

/** Reads a CSS colour token so 3D scenes follow light and dark mode. */
export function cssColor(name: string, fallback: string): string {
  const v = getComputedStyle(document.documentElement).getPropertyValue(name).trim()
  return v || fallback
}

const SIZE = 256
const cache = new Map<string, CanvasTexture>()

/**
 * The face of a tile: letter in the display serif and the score in the
 * corner, on a transparent background. Textures are cached per letter.
 */
export function letterTexture(letter: string, score?: number): CanvasTexture {
  const ink = cssColor('--tile-ink', '#3a2d1f')
  const key = `${letter}|${score ?? ''}|${ink}`
  const cached = cache.get(key)
  if (cached) return cached

  const canvas = document.createElement('canvas')
  canvas.width = SIZE
  canvas.height = SIZE
  const ctx = canvas.getContext('2d')
  if (ctx) {
    ctx.fillStyle = ink
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.font = `600 ${SIZE * 0.6}px "Fraunces Variable", Georgia, serif`
    ctx.fillText(letter, SIZE / 2, SIZE * 0.53)
    if (score !== undefined && score > 0) {
      ctx.font = `600 ${SIZE * 0.2}px "Inter Variable", system-ui, sans-serif`
      ctx.textAlign = 'right'
      ctx.textBaseline = 'alphabetic'
      ctx.fillText(String(score), SIZE * 0.9, SIZE * 0.9)
    }
  }
  const texture = new CanvasTexture(canvas)
  texture.colorSpace = SRGBColorSpace
  texture.anisotropy = 4
  cache.set(key, texture)
  return texture
}

/**
 * The back of a tile. Only the default design exists: a framed panel in the
 * accent colour. Skins will return an image texture here instead.
 */
export function backTexture(skin = 'default'): CanvasTexture {
  const color = cssColor('--tile-back', '#2f6f62')
  const key = `back|${skin}|${color}`
  const cached = cache.get(key)
  if (cached) return cached

  const canvas = document.createElement('canvas')
  canvas.width = SIZE
  canvas.height = SIZE
  const ctx = canvas.getContext('2d')
  if (ctx) {
    ctx.fillStyle = color
    ctx.fillRect(0, 0, SIZE, SIZE)
    ctx.strokeStyle = 'rgba(255,255,255,0.28)'
    ctx.lineWidth = 6
    ctx.strokeRect(SIZE * 0.14, SIZE * 0.14, SIZE * 0.72, SIZE * 0.72)
    ctx.fillStyle = 'rgba(255,255,255,0.22)'
    ctx.font = `600 ${SIZE * 0.32}px "Fraunces Variable", Georgia, serif`
    ctx.textAlign = 'center'
    ctx.textBaseline = 'middle'
    ctx.fillText('S', SIZE / 2, SIZE * 0.53)
  }
  const texture = new CanvasTexture(canvas)
  texture.colorSpace = SRGBColorSpace
  cache.set(key, texture)
  return texture
}

/** Waits until the fonts of the tile faces are ready to be drawn. */
export async function loadTileFonts(): Promise<void> {
  try {
    await Promise.all([
      document.fonts.load('600 100px "Fraunces Variable"'),
      document.fonts.load('600 40px "Inter Variable"'),
    ])
  } catch {
    // Fall back to the system serif.
  }
}
