/** @type {import('tailwindcss').Config} */
module.exports = {
  darkMode: "class",
  content: [
    "./pages/**/*.{js,ts,jsx,tsx,mdx}",
    "./components/**/*.{js,ts,jsx,tsx,mdx}",
    "./app/**/*.{js,ts,jsx,tsx,mdx}",
  ],
  theme: {
    extend: {
      colors: {
        vintage: {
          cream: "#F5F1E8",
          parchment: "#E9E3D6",
          sand: "#D4C9B4",
          clay: "#B8A98E",
          bronze: "#8C7A5A",
          sepia: "#70604A",
          ink: "#2C2620",
        },
        brand: {
          gold: "#C9A227",
          "gold-dark": "#A8821E",
          ivory: "#FBF7EE",
        },
      },
      fontFamily: {
        serif: ["Playfair Display", "Georgia", "serif"],
        sans: ["Inter", "system-ui", "sans-serif"],
      },
      animation: {
        "fade-in": "fadeIn 0.6s ease-out forwards",
        "slide-up": "slideUp 0.5s ease-out forwards",
        "float": "float 6s ease-in-out infinite",
      },
      keyframes: {
        fadeIn: {
          "0%": { opacity: "0" },
          "100%": { opacity: "1" },
        },
        slideUp: {
          "0%": { opacity: "0", transform: "translateY(20px)" },
          "100%": { opacity: "1", transform: "translateY(0)" },
        },
        float: {
          "0%, 100%": { transform: "translateY(0)" },
          "50%": { transform: "translateY(-10px)" },
        },
      },
      borderRadius: {
        "xl": "1rem",
        "2xl": "1.5rem",
        "3xl": "2rem",
      },
      boxShadow: {
        "vintage": "0 10px 30px -10px rgba(44, 38, 32, 0.15)",
        "vintage-hover": "0 20px 40px -10px rgba(44, 38, 32, 0.25)",
        "gold": "0 0 20px rgba(201, 162, 39, 0.3)",
      },
    },
  },
  plugins: [],
}
