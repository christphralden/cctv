import type { ReactNode } from 'react'
import { cn } from '@/lib/cn'
import { containerClass } from './container'

export function AppShell({ header, children }: { header: ReactNode; children: ReactNode }) {
  return (
    <div className="flex h-screen flex-col overflow-hidden bg-background text-foreground">
      {header}
      <main className="relative min-h-0 flex-1 overflow-y-auto">
        <div className={cn(containerClass, 'py-6')}>{children}</div>
      </main>
    </div>
  )
}
