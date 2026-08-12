import { useTheme } from '../hooks/useTheme'
import styles from './ThemeToggle.module.css'

export function ThemeToggle() {
  const { theme, toggleTheme } = useTheme()
  const isDark = theme === 'dark'

  return (
    <button
      type="button"
      className={styles.toggle}
      aria-pressed={isDark}
      onClick={toggleTheme}
    >
      {isDark ? '🌙 Oscuro' : '☀️ Claro'}
    </button>
  )
}
