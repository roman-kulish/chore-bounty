import { createBrowserRouter, RouterProvider, Navigate } from 'react-router'
import { Dashboard } from '@/pages/Dashboard'
import { ChoreSheet } from '@/pages/ChoreSheet'
import { Wishlist } from '@/pages/Wishlist'
import { WeekClose } from '@/pages/WeekClose'

const router = createBrowserRouter([
  { path: '/',         element: <Dashboard /> },
  { path: '/chores',   element: <ChoreSheet /> },
  { path: '/wishlist', element: <Wishlist /> },
  { path: '/close',    element: <WeekClose /> },
  { path: '*',         element: <Navigate to="/" replace /> },
])

export default function App() {
  return <RouterProvider router={router} />
}
