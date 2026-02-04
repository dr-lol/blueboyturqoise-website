import type { Config } from 'tailwindcss';

const config: Config = {
  content: [
    './pages/**/*.{js,ts,jsx,tsx,mdx}',
    './components/**/*.{js,ts,jsx,tsx,mdx}',
    './app/**/*.{js,ts,jsx,tsx,mdx}',
  ],
  theme: {
    extend: {
      colors: {
        primary: '#14B8A6',
        accent: '#0D9488',
        secondary: '#22D3EE',
        background: '#FFFFFF',
        'blue-gray': '#F0F9FF',
        slate: '#1E293B',
      },
    },
  },
  plugins: [],
};

export default config;
