import { useQuery, useMutation, useQueryClient } from '@tanstack/react-query'
import { api } from '@/lib/api'

export type DayKey = 'mon' | 'tue' | 'wed' | 'thu' | 'fri' | 'sat' | 'sun'

export type WeekTask = {
  id: number
  weekId: number
  name: string
  description: string
  applicableTo: string[] // child IDs; empty = all
  days: DayKey[]
  source: 'template' | 'custom'
  completions: TaskCompletion[]
}

export type TaskCompletion = {
  id: number
  childId: string
  day: DayKey
  completedAt: string
}

export type Week = {
  id: number
  startDate: string
  endDate: string
  status: 'active' | 'pending_review' | 'closed'
  tasks: WeekTask[]
}

// Current active week
export function useCurrentWeek() {
  return useQuery({
    queryKey: ['weeks', 'current'],
    queryFn: () => api.get<Week>('/weeks/current'),
  })
}

// Historical week by ID
export function useWeek(weekId: number | undefined) {
  return useQuery({
    queryKey: ['weeks', weekId],
    queryFn: () => api.get<Week>(`/weeks/${weekId}`),
    enabled: weekId !== undefined,
  })
}

// All weeks (for history navigator)
export function useWeeks() {
  return useQuery({
    queryKey: ['weeks'],
    queryFn: () => api.get<Week[]>('/weeks'),
  })
}

// Tick a task completion
export function useAddCompletion() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ weekId, taskId, day }: { weekId: number; taskId: number; day: DayKey }) =>
      api.post(`/weeks/${weekId}/tasks/${taskId}/completions/${day}`, {}),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['weeks'] }),
  })
}

// Remove a task completion
export function useRemoveCompletion() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ weekId, taskId, day }: { weekId: number; taskId: number; day: DayKey }) =>
      api.delete(`/weeks/${weekId}/tasks/${taskId}/completions/${day}`),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['weeks'] }),
  })
}

// Add a custom task
export function useAddTask() {
  const qc = useQueryClient()
  return useMutation({
    mutationFn: ({ weekId, task }: { weekId: number; task: Partial<WeekTask> }) =>
      api.post(`/weeks/${weekId}/tasks`, task),
    onSuccess: () => qc.invalidateQueries({ queryKey: ['weeks'] }),
  })
}
