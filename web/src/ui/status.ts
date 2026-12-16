export type Status = 'online' | 'connecting' | 'offline'

export const statusLabel: Record<Status, string> = {
  online: 'ONLINE',
  connecting: 'CONNECTING',
  offline: 'OFFLINE',
}

export const statusText: Record<Status, string> = {
  online: 'text-accent',
  connecting: 'text-amber',
  offline: 'text-destructive',
}

export const statusBg: Record<Status, string> = {
  online: 'bg-accent',
  connecting: 'bg-amber animate-pulse',
  offline: 'bg-destructive',
}
