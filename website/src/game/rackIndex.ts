/** Insert position for a point over the rack, from the visible slots. */
export function rackIndexAt(rackEl: HTMLElement, x: number, dragged: number | null): number {
  const slots = [...rackEl.querySelectorAll<HTMLElement>('[data-rack-slot]')].filter(
    (el) => Number(el.dataset.rackSlot) !== dragged,
  )
  let index = 0
  for (const el of slots) {
    const r = el.getBoundingClientRect()
    if (x > r.left + r.width / 2) index++
  }
  return index
}
