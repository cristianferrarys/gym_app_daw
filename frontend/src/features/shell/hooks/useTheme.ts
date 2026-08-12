import { useState } from 'react'
import { isTheme, resolveInitialTheme, THEME_ATTRIBUTE, THEME_STORAGE_KEY, type Theme } from '../theme'

function readDomTheme(): Theme | null {
  const attr = document.documentElement.getAttribute(THEME_ATTRIBUTE)
  return isTheme(attr) ? attr : null
}

function prefersDarkScheme(): boolean {
  try {
    return window.matchMedia?.('(prefers-color-scheme: dark)').matches ?? false
  } catch {
    return false
  }
}

function readStoredTheme(): string | null {
  try {
    return window.localStorage.getItem(THEME_STORAGE_KEY)
  } catch {
    return null
  }
}

export function useTheme(): { theme: Theme; toggleTheme: () => void } {
  // El atributo DOM (ya seteado por el script inline anti-FOUC de index.html en
  // producción) manda primero; resolveInitialTheme() es el fallback real para
  // cuando ese atributo no está presente o no es válido (tests, o si el script
  // inline no corrió).
  const [theme, setTheme] = useState<Theme>(
    () => readDomTheme() ?? resolveInitialTheme(readStoredTheme(), prefersDarkScheme()),
  )

  const toggleTheme = () => {
    const next: Theme = theme === 'dark' ? 'light' : 'dark'
    document.documentElement.setAttribute(THEME_ATTRIBUTE, next)
    setTheme(next)
    try {
      window.localStorage.setItem(THEME_STORAGE_KEY, next)
    } catch {
      // localStorage no disponible (ej. navegación privada) — el tema se aplica igual
      // para esta sesión; no se muestra error al usuario (PRD AC-06, threat R-02).
    }
  }

  return { theme, toggleTheme }
}
