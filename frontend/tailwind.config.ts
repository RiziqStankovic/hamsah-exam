import type { Config } from "tailwindcss";

const config: Config = {
  content: ["./app/**/*.{ts,tsx}", "./components/**/*.{ts,tsx}"],
  theme: {
    extend: {
      colors: {
        brand: {
          navy: "#03283a",
          blue: "#0876a6",
          sky: "#57b6f3",
          gold: "#d3ad2f",
          paper: "#f5f7f9",
        },
      },
      boxShadow: {
        card: "0 18px 45px rgba(3, 40, 58, 0.08)",
      },
    },
  },
  plugins: [],
};

export default config;

