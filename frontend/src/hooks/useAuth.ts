import { useQuery } from '@tanstack/react-query'
import { api } from '@/lib/api'

export type User = {
  email: string
  name: string
  role: 'parent' | 'child'
  id: string
  color?: string
  avatar?: string
}

export function useAuth() {
  return useQuery({
    queryKey: ['me'],
    queryFn: () => api.get<User>('/me'),
    staleTime: Infinity, // user identity doesn't change mid-session
    retry: false,
  })
}

export function useIsParent(): boolean {
  const { data } = useAuth()
  return data?.role === 'parent'
}
