import { createBrowserRouter, Navigate } from 'react-router-dom';
import { AppShell } from '@/shared/components/layout/AppShell';
import { ProtectedRoute } from '@/shared/components/ProtectedRoute';
import { AdminLayout } from '@/features/admin/components/AdminLayout';
import { AdminDashboard } from '@/features/admin/components/AdminDashboard';

export const router = createBrowserRouter([
  // Public auth pages (no shell)
  {
    path: '/login',
    lazy: () => import('@/features/auth/components/LoginPage').then(m => ({ Component: m.default })),
  },
  {
    path: '/register',
    lazy: () => import('@/features/auth/components/RegisterPage').then(m => ({ Component: m.default })),
  },

  // Protected admin section
  {
    element: <ProtectedRoute />,
    children: [
      {
        path: '/admin',
        element: <AdminLayout />,
        children: [
          { index: true, element: <AdminDashboard /> },
          {
            path: 'games',
            lazy: () => import('@/features/games/components/GameList').then(m => ({ Component: m.GameList })),
          },
          {
            path: 'tournaments',
            lazy: () => import('@/features/tournaments/components/TournamentList').then(m => ({ Component: m.TournamentList })),
          },
        ],
      },
    ],
  },

  // Public app shell
  {
    path: '/',
    element: <AppShell />,
    children: [
      {
        index: true,
        element: <Navigate to="/admin" replace />,
      },
      {
        path: 'tournaments',
        lazy: () => import('@/features/tournaments/components/TournamentList').then(m => ({ Component: m.TournamentList })),
      },
      {
        path: 'tournaments/:id',
        lazy: () => import('@/features/tournaments/components/TournamentCard').then(m => ({ Component: m.TournamentCard })),
      },
    ],
  },
]);
