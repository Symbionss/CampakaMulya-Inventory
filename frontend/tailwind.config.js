/** @type {import('tailwindcss').Config} */
export default {
  content: ['./index.html', './src/**/*.{vue,js,ts,jsx,tsx}'],
  theme: {
    extend: {
      fontFamily: {
        sans: ['"Plus Jakarta Sans"', 'Inter', 'system-ui', '-apple-system', 'Segoe UI', 'sans-serif'],
        display: ['Fraunces', 'Georgia', 'serif'],
      },
      colors: {
        // Palet hijau hutan bernuansa alam Desa Campaka Mulya.
        // Menimpa "emerald" agar seluruh komponen lama ikut berganti warna.
        emerald: {
          50: '#f3f7ee',
          100: '#e3ecd8',
          200: '#c8dab5',
          300: '#a6c28b',
          400: '#84a766',
          500: '#658c4b',
          600: '#4b7138',
          700: '#3c5a2e',
          800: '#324a28',
          900: '#2a3e23',
          950: '#152112',
        },
        sage: {
          50: '#f6f8f1',
          100: '#eaf0df',
          200: '#d6e2c2',
          300: '#b9cf9c',
          400: '#9bb978',
        },
        cream: '#fafaf5',
      },
      boxShadow: {
        soft: '0 10px 30px -12px rgba(42, 62, 35, 0.25)',
      },
    },
  },
  plugins: [],
}
