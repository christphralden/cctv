import type { ReactNode } from 'react'

export function AuthLayout({ children }: { children: ReactNode }) {
  return (
    <div className="relative flex min-h-screen items-center justify-center overflow-hidden bg-background px-4">
      <div className="absolute inset-0 bg-dither [mask-image:linear-gradient(to_bottom,black,transparent_85%)]" />
      <div className="relative w-full max-w-[360px]">{children}</div>
    </div>
  )
}
