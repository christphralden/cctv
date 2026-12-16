import { useEffect } from 'react'
import { useNavigate } from 'react-router'
import type { Camera } from '@/lib/api'

export const cameraPath = (id: string) => `/cameras/${id}`

/** Arrow-key cycling through cameras; returns a navigator for click handlers. */
export function useCameraNav(cameras: Camera[], index: number) {
  const navigate = useNavigate()
  useEffect(() => {
    if (cameras.length === 0) return
    const go = (step: number) => navigate(cameraPath(cameras[(Math.max(index, 0) + step + cameras.length) % cameras.length].id))
    const onKey = (e: KeyboardEvent) => {
      if (e.key === 'ArrowRight') go(1)
      else if (e.key === 'ArrowLeft') go(-1)
    }
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [cameras, index, navigate])
  return (id: string) => navigate(cameraPath(id))
}
