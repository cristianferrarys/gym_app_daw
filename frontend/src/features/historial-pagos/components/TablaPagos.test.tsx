import { render, screen } from '@testing-library/react'
import { describe, expect, it } from 'vitest'
import type { Pago } from '../api/pagos'
import { TablaPagos } from './TablaPagos'

const pagos: Pago[] = [
  {
    id: 'p1',
    monto: 5000,
    fecha_pago: '2026-08-01',
    metodo_pago: 'efectivo',
    fecha_vencimiento: '2026-09-01',
    plan_id: 1,
  },
  {
    id: 'p2',
    monto: 7000,
    fecha_pago: '2026-07-01',
    metodo_pago: 'tarjeta',
    fecha_vencimiento: '2026-08-15',
    plan_id: 2,
  },
]

describe('TablaPagos', () => {
  it('renderiza una fila por pago con las 5 columnas esperadas', () => {
    render(<TablaPagos pagos={pagos} />)

    const filas = screen.getAllByRole('row')
    // 1 fila de encabezado + 2 filas de datos.
    expect(filas).toHaveLength(3)

    expect(screen.getByText('5000')).toBeInTheDocument()
    expect(screen.getByText('2026-08-01')).toBeInTheDocument()
    expect(screen.getByText('efectivo')).toBeInTheDocument()
    expect(screen.getByText('2026-09-01')).toBeInTheDocument()
    expect(screen.getByText('Plan #1')).toBeInTheDocument()

    expect(screen.getByText('7000')).toBeInTheDocument()
    expect(screen.getByText('Plan #2')).toBeInTheDocument()
  })

  it('no contiene HTML sin escapar del payload de un pago (defensa contra dangerouslySetInnerHTML)', () => {
    const pagoConMarkup: Pago = {
      id: 'p3',
      monto: 1,
      fecha_pago: '<img src=x onerror=alert(1)>',
      metodo_pago: 'efectivo',
      fecha_vencimiento: '2026-09-01',
      plan_id: 3,
    }
    const { container } = render(<TablaPagos pagos={[pagoConMarkup]} />)

    expect(container.querySelector('img')).toBeNull()
    expect(container.innerHTML).toContain('&lt;img')
    expect(screen.getByText('<img src=x onerror=alert(1)>')).toBeInTheDocument()
  })

  it('renderiza una tabla vacía sin filas de datos cuando no hay pagos', () => {
    render(<TablaPagos pagos={[]} />)

    expect(screen.getAllByRole('row')).toHaveLength(1)
  })

  it('aplica una clase de CSS Module a la tabla raíz (rediseño FEAT-004)', () => {
    render(<TablaPagos pagos={pagos} />)

    expect(screen.getByRole('table').className).toBeTruthy()
  })
})
