export function Footer() {
    const year = new Date().getFullYear();

    return (
        <footer className="mt-auto border-t border-slate-200 bg-slate-50">
            <div className="mx-auto flex max-w-[72rem] flex-col items-center justify-between gap-3 px-4 py-6 sm:flex-row sm:px-6">
                <p className="m-0 text-sm text-slate-500">
                    © {year} Asterconsult Centralized Directory. All rights reserved.
                </p>
                <nav className="flex items-center gap-4">
                    <a
                        href="#"
                        className="rounded text-sm text-slate-500 no-underline transition-colors hover:text-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
                        onClick={(e) => e.preventDefault()}
                    >
                        Privacy
                    </a>
                    <a
                        href="#"
                        className="rounded text-sm text-slate-500 no-underline transition-colors hover:text-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
                        onClick={(e) => e.preventDefault()}
                    >
                        Terms
                    </a>
                    <a
                        href="#"
                        className="rounded text-sm text-slate-500 no-underline transition-colors hover:text-slate-800 focus-visible:outline-2 focus-visible:outline-offset-2 focus-visible:outline-slate-400"
                        onClick={(e) => e.preventDefault()}
                    >
                        Support
                    </a>
                </nav>
            </div>
        </footer>
    );
}
