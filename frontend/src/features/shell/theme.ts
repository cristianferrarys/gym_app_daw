export type Theme = 'light' | 'dark'
export const THEME_STORAGE_KEY = 'gymapp-theme'
export const THEME_ATTRIBUTE = 'data-theme'

export function isTheme(value: string | null): value is Theme {
  return value === 'light' || value === 'dark'
}

// Pura: sin acceso a DOM/window — recibe valores ya leídos por el caller.
// MANTENER EN SINCRONÍA CON el script inline de frontend/index.html.
export function resolveInitialTheme(storedValue: string | null, prefersDark: boolean): Theme {
  if (isTheme(storedValue)) return storedValue
  return prefersDark ? 'dark' : 'light'
}
