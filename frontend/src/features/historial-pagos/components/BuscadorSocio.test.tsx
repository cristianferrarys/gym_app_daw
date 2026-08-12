import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { BuscadorSocio } from './BuscadorSocio'

describe('BuscadorSocio', () => {
  it('actualiza el valor del input al tipear', async () => {
    const user = userEvent.setup()
    render(<BuscadorSocio onBuscar={vi.fn()} loading={false} />)

    const input = screen.getByLabelText(/código de acceso/i)
    await user.type(input, 'ABC123')

    expect(input).toHaveValue('ABC123')
  })

  it('llama a onBuscar con el código tipeado al enviar el formulario', async () => {
    const user = userEvent.setup()
    const onBuscar = vi.fn()
    render(<BuscadorSocio onBuscar={onBuscar} loading={false} />)

    await user.type(screen.getByLabelText(/código de acceso/i), 'ABC123')
    await user.click(screen.getByRole('button', { name: /buscar/i }))

    expect(onBuscar).toHaveBeenCalledWith('ABC123')
  })

  it('deshabilita el input y el botón cuando loading=true', () => {
    render(<BuscadorSocio onBuscar={vi.fn()} loading={true} />)

    expect(screen.getByLabelText(/código de acceso/i)).toBeDisabled()
    expect(screen.getByRole('button', { name: /buscar/i })).toBeDisabled()
  })

  it('aplica una clase de CSS Module al formulario raíz (rediseño FEAT-004)', () => {
    const { container } = render(<BuscadorSocio onBuscar={vi.fn()} loading={false} />)

    const form = container.querySelector('form')
    expect(form?.className).toBeTruthy()
  })
})
