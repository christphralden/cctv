import { useEffect, useRef, useState } from 'react'
import type { Camera } from '@/lib/api'

type VideoStreamElement = HTMLElement & { src: string; mode: string; video: HTMLVideoElement }

export type PlayState = 'connecting' | 'online' | 'offline'

/**
 * Mounts go2rtc's <video-stream> (MSE only, through the Go proxy) into the
 * returned ref. The player reconnects on its own after a drop; this hook
 * rebuilds it whenever the server reports the camera online again, and
 * derives a status badge from server status plus actual playback.
 */
export function useStream(id: string, serverStatus: Camera['status']) {
  const host = useRef<HTMLDivElement>(null)
  const [playing, setPlaying] = useState(false)
  const online = serverStatus === 'online'

  useEffect(() => {
    const el = host.current
    if (!el || !online) return
    const player = document.createElement('video-stream') as VideoStreamElement
    player.mode = 'mse'
    el.appendChild(player)
    player.src = `/api/v1/stream/${encodeURIComponent(id)}/ws`
    const video = player.video
    video.muted = true
    const on = () => setPlaying(true)
    const off = () => setPlaying(false)
    video.addEventListener('playing', on)
    video.addEventListener('emptied', off)
    video.addEventListener('error', off)
    return () => {
      video.removeEventListener('playing', on)
      video.removeEventListener('emptied', off)
      video.removeEventListener('error', off)
      player.remove()
      setPlaying(false)
    }
  }, [id, online])

  const state: PlayState = !online ? (serverStatus === 'offline' ? 'offline' : 'connecting') : playing ? 'online' : 'connecting'
  return { host, state }
}
