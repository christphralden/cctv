import { useQuery } from '@tanstack/react-query'
import { getSession, UnauthorizedError } from '@/lib/api'

export function useSession() {
  const { error, status } = useQuery({ queryKey: ['session'], queryFn: getSession, retry: false })
  return { status, unauthorized: error instanceof UnauthorizedError }
}
