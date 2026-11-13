// Kept apart from src/three so pages can check for 3D support without
// pulling three.js into the main bundle.

/** WebGL is available and the user did not ask for less motion. */
export function canAnimate3D(): boolean {
  if (typeof window === 'undefined') return false
  if (window.matchMedia('(prefers-reduced-motion: reduce)').matches) return false
  try {
    const canvas = document.createElement('canvas')
    return Boolean(canvas.getContext('webgl2') ?? canvas.getContext('webgl'))
  } catch {
    return false
  }
}
