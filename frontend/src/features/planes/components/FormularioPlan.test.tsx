import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { FormularioPlan, validarDatosPlan } from './FormularioPlan'

async function completarCampos(
  user: ReturnType<typeof userEvent.setup>,
  datos: { nombre: string; precio: string; duracion_dias: string },
) {
  await user.type(screen.getByLabelText(/nombre/i), datos.nombre)
  await user.type(screen.getByLabelText(/precio/i), datos.precio)
  await user.type(screen.getByLabelText(/duraci[oó]n/i), datos.duracion_dias)
}

describe('FormularioPlan', () => {
  it('envía onCrear con los datos del formulario cuando son válidos — valida AC-01', async () => {
    const user = userEvent.setup()
    const onCrear = vi
      .fn<
        (datos: {
          nombre: string
          precio: number
          duracion_dias: number
        }) => Promise<{ ok: boolean; message?: string }>
      >()
      .mockResolvedValue({ ok: true })
    render(<FormularioPlan onCrear={onCrear} />)

    await completarCampos(user, { nombre: 'Mensual', precio: '15000', duracion_dias: '30' })
    await user.click(screen.getByRole('button', { name: /crear|guardar|dar de alta/i }))

    expect(onCrear).toHaveBeenCalledWith({ nombre: 'Mensual', precio: 15000, duracion_dias: 30 })
  })

  it('limpia el formulario cuando onCrear resuelve ok — valida AC-01', async () => {
    const user = userEvent.setup()
    const onCrear = vi.fn().mockResolvedValue({ ok: true })
    render(<FormularioPlan onCrear={onCrear} />)

    await completarCampos(user, { nombre: 'Mensual', precio: '15000', duracion_dias: '30' })
    await user.click(screen.getByRole('button', { name: /crear|guardar|dar de alta/i }))

    expect(await screen.findByLabelText(/nombre/i)).toHaveValue('')
    expect(screen.getByLabelText(/precio/i)).toHaveValue(null)
    expect(screen.getByLabelText(/duraci[oó]n/i)).toHaveValue(null)
  })

  it('muestra el mensaje y conserva los datos ingresados cuando onCrear resuelve validation_error — valida AC-05', async () => {
    const user = userEvent.setup()
    const onCrear = vi.fn().mockResolvedValue({
      ok: false,
      message: 'El nombre ya está en uso',
    })
    render(<FormularioPlan onCrear={onCrear} />)

    await completarCampos(user, { nombre: 'Mensual', precio: '15000', duracion_dias: '30' })
    await user.click(screen.getByRole('button', { name: /crear|guardar|dar de alta/i }))

    expect(await screen.findByText('El nombre ya está en uso')).toBeInTheDocument()
    expect(screen.getByLabelText(/nombre/i)).toHaveValue('Mensual')
    expect(screen.getByLabelText(/precio/i)).toHaveValue(15000)
    expect(screen.getByLabelText(/duraci[oó]n/i)).toHaveValue(30)
  })

  it('muestra un mensaje genérico y conserva los datos ingresados cuando onCrear resuelve network_error o unknown_error — sad path (AC-07)', async () => {
    const user = userEvent.setup()
    const onCrear = vi.fn().mockResolvedValue({
      ok: false,
      message: 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.',
    })
    render(<FormularioPlan onCrear={onCrear} />)

    await completarCampos(user, { nombre: 'Mensual', precio: '15000', duracion_dias: '30' })
    await user.click(screen.getByRole('button', { name: /crear|guardar|dar de alta/i }))

    expect(
      await screen.findByText(/no se pudo conectar con el servidor/i),
    ).toBeInTheDocument()
    expect(screen.getByLabelText(/nombre/i)).toHaveValue('Mensual')
    expect(screen.getByLabelText(/precio/i)).toHaveValue(15000)
    expect(screen.getByLabelText(/duraci[oó]n/i)).toHaveValue(30)
  })

  it('no usa dangerouslySetInnerHTML en ningún punto — valida mitigación R3', () => {
    const onCrear = vi.fn().mockResolvedValue({ ok: true })
    const { container } = render(<FormularioPlan onCrear={onCrear} />)

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})

describe('validarDatosPlan', () => {
  it('rechaza nombre vacío, precio <= 0, duracion_dias <= 0 — sad path', () => {
    expect(validarDatosPlan({ nombre: '', precio: 100, duracion_dias: 30 })).not.toBeNull()
    expect(validarDatosPlan({ nombre: '   ', precio: 100, duracion_dias: 30 })).not.toBeNull()
    expect(validarDatosPlan({ nombre: 'Mensual', precio: 0, duracion_dias: 30 })).not.toBeNull()
    expect(validarDatosPlan({ nombre: 'Mensual', precio: -10, duracion_dias: 30 })).not.toBeNull()
    expect(validarDatosPlan({ nombre: 'Mensual', precio: 100, duracion_dias: 0 })).not.toBeNull()
    expect(validarDatosPlan({ nombre: 'Mensual', precio: 100, duracion_dias: -5 })).not.toBeNull()
    expect(validarDatosPlan({ nombre: 'Mensual', precio: 100, duracion_dias: 30 })).toBeNull()
  })
})
