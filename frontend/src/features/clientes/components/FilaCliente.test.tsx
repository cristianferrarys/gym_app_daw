import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import type { Cliente } from '../api/clientes'
import { FilaCliente } from './FilaCliente'

const cliente: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

interface RenderFilaOverrides {
  onGuardar?: ReturnType<typeof vi.fn>
  onCambiarEstado?: ReturnType<typeof vi.fn>
}

function renderFila(overrides: RenderFilaOverrides = {}) {
  const onGuardar = overrides.onGuardar ?? vi.fn().mockResolvedValue({ ok: true })
  const onCambiarEstado = overrides.onCambiarEstado ?? vi.fn().mockResolvedValue({ ok: true })
  render(
    <table>
      <tbody>
        <FilaCliente cliente={cliente} onGuardar={onGuardar} onCambiarEstado={onCambiarEstado} />
      </tbody>
    </table>,
  )
  return { onGuardar, onCambiarEstado }
}

describe('FilaCliente', () => {
  it('en modo lectura, el <select> de estado ofrece exactamente activo/inactivo/moroso — valida AC-09', () => {
    renderFila()

    const select = screen.getByRole('combobox', { name: /estado/i })
    const opciones = Array.from(select.querySelectorAll('option')).map((opcion) => opcion.getAttribute('value'))
    expect(opciones).toEqual(['activo', 'inactivo', 'moroso'])
  })

  it('cambiar el <select> invoca onCambiarEstado con el id y el nuevo valor — valida AC-08', async () => {
    const user = userEvent.setup()
    const { onCambiarEstado } = renderFila()

    await user.selectOptions(screen.getByRole('combobox', { name: /estado/i }), 'moroso')

    expect(onCambiarEstado).toHaveBeenCalledWith('c1', 'moroso')
  })

  it('click en "Editar" muestra inputs editables con los valores actuales', async () => {
    const user = userEvent.setup()
    renderFila()

    await user.click(screen.getByRole('button', { name: /editar/i }))

    expect(screen.getByLabelText(/nombre/i)).toHaveValue('Juan Pérez')
    expect(screen.getByLabelText(/email/i)).toHaveValue('juan@mail.com')
    expect(screen.getByLabelText(/tel[eé]fono/i)).toHaveValue('1122334455')
  })

  it('"Guardar" con datos válidos llama a onGuardar con el payload correcto y, en éxito, vuelve a modo lectura — valida AC-06', async () => {
    const user = userEvent.setup()
    const { onGuardar } = renderFila()

    await user.click(screen.getByRole('button', { name: /editar/i }))
    await user.clear(screen.getByLabelText(/nombre/i))
    await user.type(screen.getByLabelText(/nombre/i), 'Juan P. Editado')
    await user.click(screen.getByRole('button', { name: /guardar/i }))

    expect(onGuardar).toHaveBeenCalledWith('c1', {
      nombre: 'Juan P. Editado',
      email: 'juan@mail.com',
      telefono: '1122334455',
    })
    expect(await screen.findByRole('button', { name: /editar/i })).toBeInTheDocument()
  })

  it('"Guardar" con onGuardar resolviendo error muestra el mensaje y permanece en modo edición — valida AC-02, AC-10', async () => {
    const user = userEvent.setup()
    const onGuardar = vi.fn().mockResolvedValue({ ok: false, message: 'El email ya está en uso' })
    renderFila({ onGuardar })

    await user.click(screen.getByRole('button', { name: /editar/i }))
    await user.click(screen.getByRole('button', { name: /guardar/i }))

    expect(await screen.findByText('El email ya está en uso')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /guardar/i })).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /editar/i })).not.toBeInTheDocument()
  })

  it('"Cancelar" descarta cambios y no llama a onGuardar', async () => {
    const user = userEvent.setup()
    const { onGuardar } = renderFila()

    await user.click(screen.getByRole('button', { name: /editar/i }))
    await user.clear(screen.getByLabelText(/nombre/i))
    await user.type(screen.getByLabelText(/nombre/i), 'Nombre Descartado')
    await user.click(screen.getByRole('button', { name: /cancelar/i }))

    expect(onGuardar).not.toHaveBeenCalled()
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
    expect(screen.queryByText('Nombre Descartado')).not.toBeInTheDocument()
  })

  it('cambiar el <select> con onCambiarEstado resolviendo un error genérico muestra un mensaje inline y el <select> vuelve a reflejar cliente.estado — valida AC-10', async () => {
    const user = userEvent.setup()
    const onCambiarEstado = vi.fn().mockResolvedValue({ ok: false })
    renderFila({ onCambiarEstado })

    await user.selectOptions(screen.getByRole('combobox', { name: /estado/i }), 'moroso')

    expect(await screen.findByText(/no se pudo cambiar el estado/i)).toBeInTheDocument()
    expect(screen.getByRole('combobox', { name: /estado/i })).toHaveValue('activo')
  })
})
