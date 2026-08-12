import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it } from 'vitest'
import { THEME_ATTRIBUTE } from '../theme'
import { ThemeToggle } from './ThemeToggle'

function setDomTheme(value: string): void {
  document.documentElement.setAttribute(THEME_ATTRIBUTE, value)
}

describe('ThemeToggle', () => {
  afterEach(() => {
    document.documentElement.removeAttribute(THEME_ATTRIBUTE)
  })

  it('con theme "light" activo, muestra el label de modo claro y aria-pressed="false" (AC-07)', () => {
    setDomTheme('light')
    render(<ThemeToggle />)

    const button = screen.getByRole('button')
    expect(button).toHaveAttribute('aria-pressed', 'false')
    expect(button).toHaveTextContent(/claro/i)
  })

  it('con theme "dark" activo, muestra el label de modo oscuro y aria-pressed="true" (AC-07)', () => {
    setDomTheme('dark')
    render(<ThemeToggle />)

    const button = screen.getByRole('button')
    expect(button).toHaveAttribute('aria-pressed', 'true')
    expect(button).toHaveTextContent(/oscuro/i)
  })

  it('al hacer click invoca toggleTheme, reflejado en el atributo data-theme del DOM y en el propio botón', async () => {
    setDomTheme('light')
    const user = userEvent.setup()
    render(<ThemeToggle />)

    await user.click(screen.getByRole('button'))

    expect(document.documentElement.getAttribute(THEME_ATTRIBUTE)).toBe('dark')
    expect(screen.getByRole('button')).toHaveAttribute('aria-pressed', 'true')
    expect(screen.getByRole('button')).toHaveTextContent(/oscuro/i)
  })
})
