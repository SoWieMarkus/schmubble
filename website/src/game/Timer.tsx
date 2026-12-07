import { useEffect, useRef } from 'react'

/** Calls onDone once after ms. */
export function Timer({ ms, onDone }: { ms: number; onDone: () => void }) {
  const done = useRef(onDone)
  useEffect(() => {
    done.current = onDone
  }, [onDone])
  useEffect(() => {
    const id = setTimeout(() => done.current(), ms)
    return () => clearTimeout(id)
  }, [ms])
  return null
}
