import type { ComponentProps, MouseEvent } from 'react'

type Props = Omit<ComponentProps<'a'>, 'href'> & { href: string; onNavigate?: () => void }

/** Plain anchor that hands plain left-clicks to `onNavigate` (SPA routing stays outside ui/). */
export function SoftLink({ href, onNavigate, onClick, ...props }: Props) {
  const handle = (e: MouseEvent<HTMLAnchorElement>) => {
    onClick?.(e)
    if (!onNavigate || e.defaultPrevented || e.button !== 0 || e.metaKey || e.ctrlKey || e.shiftKey || e.altKey) return
    e.preventDefault()
    onNavigate()
  }
  return <a href={href} onClick={handle} {...props} />
}
