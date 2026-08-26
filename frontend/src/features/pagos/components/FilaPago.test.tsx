import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Pago } from '../api/pagos'
import { FilaPago } from './FilaPago'

const pago: Pago = {
  id: 'p1',
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '2026-09-26',
}

const clienteNombrePorId = { c1: 'Juan Pérez' }
const planNombrePorId = { 1: 'Mensual' }

interface RenderFilaOverrides {
  pago?: Pago
  clienteNombrePorId?: Record<string, string>
  planNombrePorId?: Record<number, string>
  onEliminar?: ReturnType<typeof vi.fn>
  onRefrescar?: ReturnType<typeof vi.fn>
}

function renderFila(overrides: RenderFilaOverrides = {}) {
  const onEliminar = overrides.onEliminar ?? vi.fn().mockResolvedValue({ ok: true })
  const onRefrescar = overrides.onRefrescar ?? vi.fn()
  render(
    <table>
      <tbody>
        <FilaPago
          pago={overrides.pago ?? pago}
          clienteNombrePorId={overrides.clienteNombrePorId ?? clienteNombrePorId}
          planNombrePorId={overrides.planNombrePorId ?? planNombrePorId}
          onEliminar={onEliminar}
          onRefrescar={onRefrescar}
        />
      </tbody>
    </table>,
  )
  return { onEliminar, onRefrescar }
}

describe('FilaPago', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('renderiza fecha de pago, monto, método de pago, fecha de vencimiento y los nombres resueltos vía los mapas', () => {
    renderFila()

    expect(screen.getByText('2026-08-26')).toBeInTheDocument()
    expect(screen.getByText('15000')).toBeInTheDocument()
    expect(screen.getByText('efectivo')).toBeInTheDocument()
    expect(screen.getByText('2026-09-26')).toBeInTheDocument()
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
    expect(screen.getByText('Mensual')).toBeInTheDocument()
  })

  it('usa el fallback #xxxxxxxx cuando el cliente_id/plan_id no está en el mapa', () => {
    const pagoDesconocido: Pago = { ...pago, cliente_id: 'c-ausente-uuid', plan_id: 99 }
    renderFila({ pago: pagoDesconocido, clienteNombrePorId: {}, planNombrePorId: {} })

    expect(screen.getByText('#c-ausent')).toBeInTheDocument()
    expect(screen.getByText('#99')).toBeInTheDocument()
  })

  it('"Eliminar" pide confirmación vía window.confirm y solo llama a onEliminar si se confirma — valida AC-07', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const { onEliminar } = renderFila()

    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    expect(window.confirm).toHaveBeenCalled()
    expect(onEliminar).toHaveBeenCalledWith('p1')
  })

  it('si window.confirm devuelve false, no se llama a onEliminar', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(false)
    const { onEliminar } = renderFila()

    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    expect(onEliminar).not.toHaveBeenCalled()
  })

  it('si onEliminar resuelve not_found, muestra el mensaje de que el pago ya no existe y dispara onRefrescar — corrección AC-09', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const onEliminar = vi.fn().mockResolvedValue({ ok: false, message: 'not_found' })
    const { onRefrescar } = renderFila({ onEliminar })

    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    expect(await screen.findByText(/ya no existe/i)).toBeInTheDocument()
    expect(onRefrescar).toHaveBeenCalled()
  })

  it('no usa dangerouslySetInnerHTML en ningún punto', () => {
    const { container } = render(
      <table>
        <tbody>
          <FilaPago
            pago={pago}
            clienteNombrePorId={clienteNombrePorId}
            planNombrePorId={planNombrePorId}
            onEliminar={vi.fn().mockResolvedValue({ ok: true })}
            onRefrescar={vi.fn()}
          />
        </tbody>
      </table>,
    )

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})
