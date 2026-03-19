import { Link } from "react-router-dom";

export default function Logo() {
  return (
    <Link to="/" className="flex items-center gap-4 group">
      <div className="flex items-center gap-4">
        {/* Larger Icon */}
        {/* <div className="w-12 h-12 flex items-center justify-center">
          <svg
            viewBox="0 0 200 60"
            className="w-12 h-12" // ← Increased size
            fill="none"
            xmlns="http://www.w3.org/2000/svg"
          >
            <defs>
              <style>
                {`
                  .logo-link { 
                    stroke: currentColor; 
                    stroke-width: 4px;      // ← Thicker stroke
                    stroke-linecap: round;
                    stroke-linejoin: round;
                  }
                `}
              </style>
            </defs>

            <g>
              <path
                className="logo-link"
                d="M30.73 34.8a8.31 8.31 0 0 1-11.72-11.72l6.23-6.23"
              />
              <path
                className="logo-link"
                d="M19.08 23.08l10.87-10.87a8.29 8.29 0 0 1 11.72 11.72l-4.7 4.7"
              />
              <polyline
                className="logo-link"
                points="47 13.08 47 21 39.08 21"
              />
              <line
                className="logo-link"
                x1="47"
                y1="13.08"
                x2="35.08"
                y2="25"
              />
            </g>
          </svg>
        </div> */}

        {/* Text */}
        <div>
          <h1 className="text-4xl font-semibold tracking-tighter text-heading">
            Go<span className="text-button">Linkr</span>
          </h1>
        </div>
      </div>

      {/* Tagline */}
      <div className="hidden sm:flex items-center gap-1.5 pl-3 border-l border-border">
        <span className="text-xs font-mono tracking-[2.5px] text-paragraph font-medium">
          FAST • RELIABLE
        </span>
      </div>
    </Link>
  );
}
