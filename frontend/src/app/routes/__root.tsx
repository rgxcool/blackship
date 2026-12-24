import { createRootRoute, Outlet, useLocation } from '@tanstack/react-router';
import { useEffect } from 'react';
import { getToken, isAuthConfigured, login } from '@/shared/auth';
import { Header } from '@/widgets/header';
import { Sidebar } from '@/widgets/sidebar';

function RootLayout() {
    const isDirectoryWorkspacePage = useLocation({
        select: (location) =>
            ['/universities', '/courses', '/activity-logs'].includes(location.pathname) ||
            location.pathname.startsWith('/universities/'),
    });

    return (
        <div className={`flex ${isDirectoryWorkspacePage ? 'h-dvh overflow-hidden' : 'min-h-screen'} bg-slate-50 text-slate-900`}>
            <Sidebar />
            <div className={`flex ${isDirectoryWorkspacePage ? 'h-full min-h-0 overflow-hidden' : 'min-h-screen'} min-w-0 flex-1 flex-col`}>
                <div className="shrink-0 lg:hidden">
                    <Header />
                </div>
                <div className={isDirectoryWorkspacePage ? 'flex min-h-0 flex-1 flex-col overflow-hidden' : 'flex-1'}>
                    <Outlet />
                </div>
            </div>
        </div>
    );
}

export const Route = createRootRoute({
  component: RootComponent,
});

function RootComponent() {
  const isCallback = useLocation({ select: (l) => l.pathname === '/callback' });
  const authConfigured = isAuthConfigured();
  const allowed = !authConfigured || isCallback || getToken() !== null;

  useEffect(() => {
    if (authConfigured && !allowed) login();
  }, [allowed, authConfigured]);

  if (isCallback) return <Outlet />;
  if (!allowed) return <p>Redirecting to sign in…</p>;

  return <RootLayout />;
}
