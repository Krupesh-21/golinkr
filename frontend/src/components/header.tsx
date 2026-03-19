import { Link, useLocation } from "react-router-dom";
import ThemeToggle from "./theme-toggle";
import Logo from "./logo";

export default function Header() {
  const location = useLocation();

  return (
    <header className="border-b border-border bg-surface sticky top-0 z-50">
      <div className="max-w-6xl mx-auto px-6 py-5 flex items-center justify-between">
        {/* Logo */}
        <Logo />

        {/* Navigation */}
        <nav className="flex items-center gap-8">
          <Link
            to="/"
            className={`text-sm font-medium transition-colors hover:text-button ${
              location.pathname === "/" ? "text-button" : "text-paragraph"
            }`}
          >
            Shorten
          </Link>
          <Link
            to="/dashboard"
            className={`text-sm font-medium transition-colors hover:text-button ${
              location.pathname === "/dashboard"
                ? "text-button"
                : "text-paragraph"
            }`}
          >
            Dashboard
          </Link>

          <ThemeToggle />
        </nav>
      </div>
    </header>
  );
}
