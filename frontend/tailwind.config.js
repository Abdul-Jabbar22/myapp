export default {
  content: ['./index.html', './src/**/*.{vue,ts}'],
  darkMode: ['class', '.theme-dark'],
  // Preflight stays off so screens that still use style.css keep their look.
  corePlugins: { preflight: false },
};
