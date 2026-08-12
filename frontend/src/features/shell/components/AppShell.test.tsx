import { render, screen } from '@testing-library/react'
import { afterEach, describe, expect, it } from 'vitest'
import { THEME_ATTRIBUTE } from '../theme'
import { AppShell } from './AppShell'

describe('AppShell', () => {
  afterEach(() => {
    document.documentElement.removeAttribute(THEME_ATTRIBUTE)
  })

  it('renderiza su children dentro del layout (FR-01)', () => {
    render(
      <AppShell>
        <div data-testid="child">hi</div>
      </AppShell>,
    )

    expect(screen.getByTestId('child')).toBeInTheDocument()
  })

  it('renderiza el ThemeToggle en la barra superior (FR-01)', () => {
    render(
      <AppShell>
        <div data-testid="child">hi</div>
      </AppShell>,
    )

    expect(screen.getByRole('button', { name: /claro|oscuro/i })).toBeInTheDocument()
  })
})
