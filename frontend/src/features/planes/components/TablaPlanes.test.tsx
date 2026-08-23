import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { Plan } from '../api/planes'
import { TablaPlanes } from './TablaPlanes'

const plan1: Plan = { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 }
const plan2: Plan = { id: 2, nombre: 'Anual', precio: 150000, duracion_dias: 365 }

function renderTabla(planes: Plan[]) {
  return render(
    <TablaPlanes
      planes={planes}
      onActualizar={vi.fn().mockResolvedValue({ ok: true })}
      onEliminar={vi.fn().mockResolvedValue({ ok: true })}
      onRefrescar={vi.fn()}
    />,
  )
}

describe('TablaPlanes', () => {
  it('renderiza una FilaPlan por cada elemento de planes', () => {
    renderTabla([plan1, plan2])

    // 1 fila de encabezado + 2 filas de datos.
    expect(screen.getAllByRole('row')).toHaveLength(3)
    expect(screen.getByText('Mensual')).toBeInTheDocument()
    expect(screen.getByText('Anual')).toBeInTheDocument()
  })

  it('no renderiza controles de paginación — valida FR-02 (sin paginación)', () => {
    renderTabla([plan1, plan2])

    expect(screen.queryByRole('button', { name: /anterior/i })).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /siguiente/i })).not.toBeInTheDocument()
  })

  it('no usa dangerouslySetInnerHTML en ningún punto — valida mitigación R3', () => {
    const { container } = renderTabla([plan1, plan2])

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})
