import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'

export type WishlistItem = {
  id: number
  childId: string
  name: string
  price?: number
  addedAt: string
  cooldownExpiresAt: string
  expiresAt: string
  isCooldownDone: boolean     // cooldownExpiresAt <= now
  isExpiringSoon: boolean     // expiresAt - now < 48h
}

export type WishlistByChild = {
  childId: string
  childName: string
  items: WishlistItem[]
}

export function useWishlist() {
  return useQuery({
    queryKey: ['wishlist'],
    queryFn: () => api.get<WishlistByChild[]>('/wishlist'),
  })
}

export function useAddWishlistItem() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (item: { name: string; price?: number }) =>
      api.post('/wishlist', item),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['wishlist'] }),
  })
}

export function useRemoveWishlistItem() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: (itemId: number) => api.delete(`/wishlist/${itemId}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['wishlist'] }),
  })
}
