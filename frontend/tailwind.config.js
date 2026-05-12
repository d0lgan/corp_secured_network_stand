/** @type {import('tailwindcss').Config} */
import primeui from 'tailwindcss-primeui'

export default {
  content: ['./index.html', './src/**/*.{vue,ts,js}'],
  darkMode: ['selector', '.app-dark'],
  theme: {
    extend: {},
  },
  plugins: [primeui],
}
