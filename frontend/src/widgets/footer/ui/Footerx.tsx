export function Footer() {
    const year = new Date().getFullYear();

    return (
        <footer className="mt-auto border-t border-slate-200 bg-slate-50">
            <div className="mx-auto flex max-w-6xl flex-col items-center justify-between gap-3 px-4 py-6 sm:flex-row sm:px-6">
                <p className="text-sm text-slate-500">
                    © {year} Blackship. All rights reserved.
                </p>
                <nav className="flex items-center gap-4 text-sm text-slate-500">
                    <a
                        href="#"
                        className="transition hover:text-slate-800"
                        onClick={(e) => e.preventDefault()}
                    >
                        Privacy
                    </a>
                    <a
                        href="#"
                        className="transition hover:text-slate-800"
                        onClick={(e) => e.preventDefault()}
                    >
                        Terms
                    </a>
                    <a
                        href="#"
                        className="transition hover:text-slate-800"
                        onClick={(e) => e.preventDefault()}
                    >
                        Support
                    </a>
                </nav>
            </div>
        </footer>
    );
}