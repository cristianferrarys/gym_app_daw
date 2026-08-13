import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { Paginacion } from './Paginacion'

describe('Paginacion', () => {
  it('deshabilita "Anterior" cuando page === 1', () => {
    render(<Paginacion page={1} total={40} size={20} onAnterior={vi.fn()} onSiguiente={vi.fn()} />)

    expect(screen.getByRole('button', { name: /anterior/i })).toBeDisabled()
  })

  it('deshabilita "Siguiente" cuando page * size >= total', () => {
    render(<Paginacion page={2} total={40} size={20} onAnterior={vi.fn()} onSiguiente={vi.fn()} />)

    expect(screen.getByRole('button', { name: /siguiente/i })).toBeDisabled()
  })

  it('invoca onSiguiente/onAnterior al clickear cada botón', async () => {
    const user = userEvent.setup()
    const onAnterior = vi.fn()
    const onSiguiente = vi.fn()
    render(
      <Paginacion page={2} total={60} size={20} onAnterior={onAnterior} onSiguiente={onSiguiente} />,
    )

    await user.click(screen.getByRole('button', { name: /anterior/i }))
    await user.click(screen.getByRole('button', { name: /siguiente/i }))

    expect(onAnterior).toHaveBeenCalledTimes(1)
    expect(onSiguiente).toHaveBeenCalledTimes(1)
  })
})
