import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Cliente } from '../../clientes/api/clientes'
import type { Plan } from '../../planes/api/planes'
import { FormularioPago, validarDatosPago } from './FormularioPago'

const CLIENTES: Cliente[] = [
  {
    id: 'c1',
    nombre: 'Juan Perez',
    email: 'juan@example.com',
    telefono: '111',
    codigo_acceso: 'ABC123',
    estado: 'activo',
  },
  {
    id: 'c2',
    nombre: 'Maria Lopez',
    email: 'maria@example.com',
    telefono: '222',
    codigo_acceso: 'DEF456',
    estado: 'activo',
  },
]

const PLANES: Plan[] = [
  { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 },
  { id: 2, nombre: 'Trimestral', precio: 40000, duracion_dias: 90 },
]

async function completarCampos(
  user: ReturnType<typeof userEvent.setup>,
  datos: {
    cliente: string
    plan: string
    monto: string
    fechaPago: string
    metodo: string
    fechaVencimiento: string
  },
) {
  await user.selectOptions(screen.getByLabelText(/^cliente$/i), datos.cliente)
  await user.selectOptions(screen.getByLabelText(/^plan$/i), datos.plan)
  await user.clear(screen.getByLabelText(/monto/i))
  await user.type(screen.getByLabelText(/monto/i), datos.monto)
  await user.type(screen.getByLabelText(/fecha de pago/i), datos.fechaPago)
  await user.selectOptions(screen.getByLabelText(/m[eé]todo de pago/i), datos.metodo)
  await user.type(screen.getByLabelText(/fecha de vencimiento/i), datos.fechaVencimiento)
}

describe('FormularioPago', () => {
  it('envía onRegistrar con los datos correctos, con plan_id como number — valida AC-02', async () => {
    const user = userEvent.setup()
    const onRegistrar = vi.fn().mockResolvedValue({ ok: true })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    await completarCampos(user, {
      cliente: 'c2',
      plan: '2',
      monto: '40000',
      fechaPago: '2026-08-26',
      metodo: 'tarjeta',
      fechaVencimiento: '2026-11-26',
    })
    await user.click(screen.getByRole('button', { name: /registrar/i }))

    expect(onRegistrar).toHaveBeenCalledWith({
      cliente_id: 'c2',
      plan_id: 2,
      monto: 40000,
      fecha_pago: '2026-08-26',
      metodo_pago: 'tarjeta',
      fecha_vencimiento: '2026-11-26',
    })
    // plan_id debe llegar como número, nunca como string
    expect(typeof onRegistrar.mock.calls[0][0].plan_id).toBe('number')
  })

  it('deshabilita el botón de envío y los campos cuando deshabilitado=true — valida AC-11', () => {
    const onRegistrar = vi.fn().mockResolvedValue({ ok: true })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={true}
        onRegistrar={onRegistrar}
      />,
    )

    expect(screen.getByRole('button', { name: /registrar/i })).toBeDisabled()
    expect(screen.getByLabelText(/^cliente$/i)).toBeDisabled()
    expect(screen.getByLabelText(/^plan$/i)).toBeDisabled()
    expect(screen.getByLabelText(/monto/i)).toBeDisabled()
    expect(screen.getByLabelText(/fecha de pago/i)).toBeDisabled()
    expect(screen.getByLabelText(/m[eé]todo de pago/i)).toBeDisabled()
    expect(screen.getByLabelText(/fecha de vencimiento/i)).toBeDisabled()
  })

  it('muestra el mensaje y conserva los datos ingresados cuando onRegistrar resuelve validation_error — valida AC-08', async () => {
    const user = userEvent.setup()
    const onRegistrar = vi.fn().mockResolvedValue({
      ok: false,
      message: 'El cliente indicado no existe',
    })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    await completarCampos(user, {
      cliente: 'c2',
      plan: '2',
      monto: '40000',
      fechaPago: '2026-08-26',
      metodo: 'tarjeta',
      fechaVencimiento: '2026-11-26',
    })
    await user.click(screen.getByRole('button', { name: /registrar/i }))

    expect(await screen.findByText('El cliente indicado no existe')).toBeInTheDocument()
    expect(screen.getByLabelText(/^cliente$/i)).toHaveValue('c2')
    expect(screen.getByLabelText(/^plan$/i)).toHaveValue('2')
    expect(screen.getByLabelText(/monto/i)).toHaveValue(40000)
    expect(screen.getByLabelText(/fecha de pago/i)).toHaveValue('2026-08-26')
    expect(screen.getByLabelText(/m[eé]todo de pago/i)).toHaveValue('tarjeta')
    expect(screen.getByLabelText(/fecha de vencimiento/i)).toHaveValue('2026-11-26')
  })

  it('muestra un mensaje genérico y conserva los datos cuando onRegistrar resuelve network_error — valida AC-10', async () => {
    const user = userEvent.setup()
    const onRegistrar = vi.fn().mockResolvedValue({
      ok: false,
      message: 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.',
    })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    await completarCampos(user, {
      cliente: 'c1',
      plan: '1',
      monto: '15000',
      fechaPago: '2026-08-26',
      metodo: 'efectivo',
      fechaVencimiento: '2026-09-26',
    })
    await user.click(screen.getByRole('button', { name: /registrar/i }))

    expect(
      await screen.findByText(/no se pudo conectar con el servidor/i),
    ).toBeInTheDocument()
    expect(screen.getByLabelText(/^cliente$/i)).toHaveValue('c1')
    expect(screen.getByLabelText(/monto/i)).toHaveValue(15000)
  })

  it('limpia el formulario cuando onRegistrar resuelve ok', async () => {
    const user = userEvent.setup()
    const onRegistrar = vi.fn().mockResolvedValue({ ok: true })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    await completarCampos(user, {
      cliente: 'c2',
      plan: '2',
      monto: '40000',
      fechaPago: '2026-08-26',
      metodo: 'tarjeta',
      fechaVencimiento: '2026-11-26',
    })
    await user.click(screen.getByRole('button', { name: /registrar/i }))

    expect(await screen.findByLabelText(/monto/i)).toHaveValue(null)
    expect(screen.getByLabelText(/fecha de pago/i)).toHaveValue('')
    expect(screen.getByLabelText(/fecha de vencimiento/i)).toHaveValue('')
  })

  it('arranca sin cliente ni plan preseleccionados — selección explícita obligatoria', () => {
    const onRegistrar = vi.fn().mockResolvedValue({ ok: true })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    expect(screen.getByLabelText(/^cliente$/i)).toHaveValue('')
    expect(screen.getByLabelText(/^plan$/i)).toHaveValue('')
  })

  it('no envía y muestra el error de validación si se intenta registrar sin elegir cliente ni plan', async () => {
    const user = userEvent.setup()
    const onRegistrar = vi.fn().mockResolvedValue({ ok: true })
    render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    await user.click(screen.getByRole('button', { name: /registrar/i }))

    expect(onRegistrar).not.toHaveBeenCalled()
    expect(await screen.findByText('Debés seleccionar un cliente')).toBeInTheDocument()
  })

  it('no usa dangerouslySetInnerHTML en ningún punto — valida mitigación R3', () => {
    const onRegistrar = vi.fn().mockResolvedValue({ ok: true })
    const { container } = render(
      <FormularioPago
        clientes={CLIENTES}
        planes={PLANES}
        deshabilitado={false}
        onRegistrar={onRegistrar}
      />,
    )

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})

describe('validarDatosPago', () => {
  it('rechaza cliente_id/plan_id vacíos, monto <= 0 y fechas vacías — sad path', () => {
    const base = {
      cliente_id: 'c1',
      plan_id: 1,
      monto: 15000,
      fecha_pago: '2026-08-26',
      metodo_pago: 'efectivo' as const,
      fecha_vencimiento: '2026-09-26',
    }

    expect(validarDatosPago({ ...base, cliente_id: '' })).not.toBeNull()
    expect(validarDatosPago({ ...base, plan_id: 0 })).not.toBeNull()
    expect(validarDatosPago({ ...base, plan_id: Number.NaN })).not.toBeNull()
    expect(validarDatosPago({ ...base, monto: 0 })).not.toBeNull()
    expect(validarDatosPago({ ...base, monto: -10 })).not.toBeNull()
    expect(validarDatosPago({ ...base, fecha_pago: '' })).not.toBeNull()
    expect(validarDatosPago({ ...base, fecha_vencimiento: '' })).not.toBeNull()
    expect(validarDatosPago(base)).toBeNull()
  })
})
