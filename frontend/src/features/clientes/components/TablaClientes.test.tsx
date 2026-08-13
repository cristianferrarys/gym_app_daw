import { render, screen } from '@testing-library/react'
import { describe, expect, it, vi } from 'vitest'
import type { Cliente } from '../api/clientes'
import { TablaClientes } from './TablaClientes'

const cliente1: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

const cliente2: Cliente = {
  id: 'c2',
  nombre: 'Ana Gómez',
  email: 'ana@mail.com',
  telefono: '1133445566',
  codigo_acceso: 'DEF456',
  estado: 'moroso',
}

describe('TablaClientes', () => {
  it('renderiza una FilaCliente por cada elemento de clientes', () => {
    render(
      <TablaClientes clientes={[cliente1, cliente2]} onGuardar={vi.fn()} onCambiarEstado={vi.fn()} />,
    )

    // 1 fila de encabezado + 2 filas de datos.
    expect(screen.getAllByRole('row')).toHaveLength(3)
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
    expect(screen.getByText('Ana Gómez')).toBeInTheDocument()
  })

  it('actualiza el número de filas cuando clientes cambia (ej. tras un not_found filtrado por el hook) — valida AC-07 a nivel de tabla', () => {
    const { rerender } = render(
      <TablaClientes clientes={[cliente1, cliente2]} onGuardar={vi.fn()} onCambiarEstado={vi.fn()} />,
    )
    expect(screen.getAllByRole('row')).toHaveLength(3)

    rerender(<TablaClientes clientes={[cliente2]} onGuardar={vi.fn()} onCambiarEstado={vi.fn()} />)

    expect(screen.getAllByRole('row')).toHaveLength(2)
    expect(screen.queryByText('Juan Pérez')).not.toBeInTheDocument()
    expect(screen.getByText('Ana Gómez')).toBeInTheDocument()
  })
})
