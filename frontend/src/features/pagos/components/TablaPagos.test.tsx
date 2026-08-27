import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { Pago } from '../api/pagos'
import { TablaPagos } from './TablaPagos'

const pago1: Pago = {
  id: 'p1',
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '2026-09-26',
}

const pago2: Pago = { ...pago1, id: 'p2', cliente_id: 'c2', monto: 20000 }

const clienteNombrePorId = { c1: 'Juan Pérez', c2: 'Ana Gómez' }
const planNombrePorId = { 1: 'Mensual' }

function renderTabla(pagos: Pago[]) {
  return render(
    <TablaPagos
      pagos={pagos}
      clienteNombrePorId={clienteNombrePorId}
      planNombrePorId={planNombrePorId}
      onEliminar={vi.fn().mockResolvedValue({ ok: true })}
      onRefrescar={vi.fn()}
    />,
  )
}

describe('TablaPagos', () => {
  it('renderiza una FilaPago por cada elemento de pagos', () => {
    renderTabla([pago1, pago2])

    // 1 fila de encabezado + 2 filas de datos.
    expect(screen.getAllByRole('row')).toHaveLength(3)
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
    expect(screen.getByText('Ana Gómez')).toBeInTheDocument()
  })

  it('muestra un mensaje cuando pagos está vacío', () => {
    renderTabla([])

    expect(screen.getByText(/no hay pagos/i)).toBeInTheDocument()
  })

  it('no usa dangerouslySetInnerHTML en ningún punto', () => {
    const { container } = renderTabla([pago1, pago2])

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})
