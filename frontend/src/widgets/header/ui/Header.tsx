import { useState, useRef, useEffect } from 'react';
import { Link } from '@tanstack/react-router';
import './Header.css';

export function Header() {
    const [open, setOpen] = useState(false);
    const menuRef = useRef<HTMLDivElement>(null);

    useEffect(() => {
        function handleClickOutside(event: MouseEvent) {
            if (menuRef.current && !menuRef.current.contains(event.target as Node)) {
                setOpen(false);
            }
        }

        document.addEventListener('mousedown', handleClickOutside);
        return () => document.removeEventListener('mousedown', handleClickOutside);
    }, []);

    const handleLogout = () => {
        setOpen(false);
        // TODO: wire to real auth logout when available
        console.log('Logout clicked');
    };

    return (
        <header className="app-header">
            <div className="app-header__inner">
                <div className="app-header__left">
                    <Link to="/" className="app-header__brand">
                        <span className="app-header__logo">A</span>
                        <span className="app-header__brand-name">Asterconsult</span>
                    </Link>

                    <nav className="app-header__nav">
                        <Link
                            to="/courses"
                            className="app-header__link"
                            activeOptions={{ exact: true }}
                        >
                            Courses
                        </Link>
                    </nav>
                </div>

                <div className="app-header__menu-wrap" ref={menuRef}>
                    <button
                        type="button"
                        onClick={() => setOpen((prev) => !prev)}
                        className="app-header__profile-btn"
                        aria-label="Open profile menu"
                        aria-expanded={open}
                        aria-haspopup="true"
                    >
                        <svg
                            xmlns="http://www.w3.org/2000/svg"
                            viewBox="0 0 24 24"
                            fill="currentColor"
                            className="app-header__profile-icon"
                            aria-hidden="true"
                        >
                            <path
                                fillRule="evenodd"
                                d="M7.5 6a4.5 4.5 0 1 1 9 0 4.5 4.5 0 0 1-9 0ZM3.751 20.105a8.25 8.25 0 0 1 16.498 0 .75.75 0 0 1-.437.695A18.683 18.683 0 0 1 12 22.5c-2.786 0-5.433-.608-7.812-1.7a.75.75 0 0 1-.437-.695Z"
                                clipRule="evenodd"
                            />
                        </svg>
                    </button>

                    {open && (
                        <div
                            className="app-header__menu"
                            role="menu"
                            aria-orientation="vertical"
                        >
                            <div className="app-header__menu-meta">
                                <p className="app-header__menu-title">Account</p>
                                <p className="app-header__menu-subtitle">Signed in</p>
                            </div>
                            <button
                                type="button"
                                onClick={handleLogout}
                                role="menuitem"
                                className="app-header__logout"
                            >
                                <svg
                                    xmlns="http://www.w3.org/2000/svg"
                                    viewBox="0 0 20 20"
                                    fill="currentColor"
                                    className="app-header__logout-icon"
                                    aria-hidden="true"
                                >
                                    <path
                                        fillRule="evenodd"
                                        d="M3 4.25A2.25 2.25 0 0 1 5.25 2h5.5A2.25 2.25 0 0 1 13 4.25v2a.75.75 0 0 1-1.5 0v-2a.75.75 0 0 0-.75-.75h-5.5a.75.75 0 0 0-.75.75v11.5c0 .414.336.75.75.75h5.5a.75.75 0 0 0 .75-.75v-2a.75.75 0 0 1 1.5 0v2A2.25 2.25 0 0 1 10.75 18h-5.5A2.25 2.25 0 0 1 3 15.75V4.25Z"
                                        clipRule="evenodd"
                                    />
                                    <path
                                        fillRule="evenodd"
                                        d="M19 10a.75.75 0 0 0-.75-.75H8.704l1.048-.943a.75.75 0 1 0-1.004-1.114l-2.5 2.25a.75.75 0 0 0 0 1.114l2.5 2.25a.75.75 0 1 0 1.004-1.114l-1.048-.943h9.546A.75.75 0 0 0 19 10Z"
                                        clipRule="evenodd"
                                    />
                                </svg>
                                Log out
                            </button>
                        </div>
                    )}
                </div>
            </div>
        </header>
    );
}
