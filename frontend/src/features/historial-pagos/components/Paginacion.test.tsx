import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import { Paginacion } from './Paginacion'

describe('Paginacion', () => {
  it('deshabilita "Siguiente" cuando page*size >= total', () => {
    render(
      <Paginacion
        page={2}
        total={40}
        size={20}
        onAnterior={vi.fn()}
        onSiguiente={vi.fn()}
      />,
    )

    expect(screen.getByRole('button', { name: /siguiente/i })).toBeDisabled()
  })

  it('deshabilita "Anterior" en page=1', () => {
    render(
      <Paginacion page={1} total={40} size={20} onAnterior={vi.fn()} onSiguiente={vi.fn()} />,
    )

    expect(screen.getByRole('button', { name: /anterior/i })).toBeDisabled()
  })

  it('habilita ambos botones en un caso intermedio', () => {
    render(
      <Paginacion page={2} total={60} size={20} onAnterior={vi.fn()} onSiguiente={vi.fn()} />,
    )

    expect(screen.getByRole('button', { name: /anterior/i })).toBeEnabled()
    expect(screen.getByRole('button', { name: /siguiente/i })).toBeEnabled()
  })

  it('aplica una clase de CSS Module al contenedor raíz (rediseño FEAT-004)', () => {
    const { container } = render(
      <Paginacion page={2} total={60} size={20} onAnterior={vi.fn()} onSiguiente={vi.fn()} />,
    )

    expect((container.firstChild as HTMLElement).className).toBeTruthy()
  })
})
