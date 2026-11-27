import './Footer.css';

export function Footer() {
    const year = new Date().getFullYear();

    return (
        <footer className="app-footer">
            <div className="app-footer__inner">
                <p className="app-footer__copy">
                    © {year} Asterconsult Centralized Directory. All rights reserved.
                </p>
                <nav className="app-footer__nav">
                    <a
                        href="#"
                        className="app-footer__link"
                        onClick={(e) => e.preventDefault()}
                    >
                        Privacy
                    </a>
                    <a
                        href="#"
                        className="app-footer__link"
                        onClick={(e) => e.preventDefault()}
                    >
                        Terms
                    </a>
                    <a
                        href="#"
                        className="app-footer__link"
                        onClick={(e) => e.preventDefault()}
                    >
                        Support
                    </a>
                </nav>
            </div>
        </footer>
    );
}
