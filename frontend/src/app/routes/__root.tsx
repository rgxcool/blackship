import { createRootRoute, Outlet } from '@tanstack/react-router';
import { Header } from '@/widgets/header';
import { Footer } from '@/widgets/footer';

function RootLayout() {
    return (
        <div className="flex min-h-screen flex-col bg-white text-slate-900">
            <Header />
            <div className="flex-1">
                <Outlet />
            </div>
            <Footer />
        </div>
    );
}

export const Route = createRootRoute({
    component: RootLayout,
});