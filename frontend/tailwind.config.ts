/** @type {import('tailwindcss').Config} */
export default {
  content: ["./index.html", "./src/**/*.{js,ts,jsx,tsx}"],
  darkMode: "class",
  theme: {
    extend: {
      colors: {
        dark: {
          bg: "#0f0e17",
          surface: "#1a1925",
          text: "#ffffff",
          "text-secondary": "#a7a9be",
          accent: "#ff8906",
          "accent-secondary": "#e53170",
          danger: "#f25f4c",
          border: "#2f2e3d",
        },

        light: {
          bg: "#f8f7f4",
          surface: "#ffffff",
          text: "#1c1b2e",
          "text-secondary": "#6b6a7f",
          accent: "#ff8906",
          "accent-secondary": "#e53170",
          danger: "#f25f4c",
          border: "#e5e4e0",
        },
      },
    },
  },
  plugins: [],
};
