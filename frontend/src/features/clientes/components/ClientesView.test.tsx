import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as clientesApi from '../api/clientes'
import type { Cliente } from '../api/clientes'
import { ClientesView } from './ClientesView'

const cliente: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

const nuevoCliente: Cliente = {
  id: 'c2',
  nombre: 'Ana Gómez',
  email: 'ana@mail.com',
  telefono: '1133445566',
  codigo_acceso: 'DEF456',
  estado: 'activo',
}

describe('ClientesView', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('al montar, llama a cargar(1) y renderiza la tabla en success — valida AC-04', async () => {
    const listarSpy = vi
      .spyOn(clientesApi, 'listarClientes')
      .mockResolvedValue({ kind: 'ok', data: [cliente], total: 1 })

    render(<ClientesView />)

    await waitFor(() => expect(screen.getByRole('table')).toBeInTheDocument())
    expect(listarSpy).toHaveBeenCalledWith(1)
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
  })

  it('en status:"success" muestra el total de clientes del envelope junto con la tabla — valida AC-04', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente],
      total: 42,
    })

    render(<ClientesView />)

    await waitFor(() => expect(screen.getByRole('table')).toBeInTheDocument())
    expect(screen.getByText(/42 clientes registrados/i)).toBeInTheDocument()
  })

  it('en status:"loading" muestra el indicador de carga', async () => {
    let resolveListar: (value: clientesApi.ListarClientesResult) => void = () => {}
    const pending = new Promise<clientesApi.ListarClientesResult>((resolve) => {
      resolveListar = resolve
    })
    vi.spyOn(clientesApi, 'listarClientes').mockReturnValue(pending)

    render(<ClientesView />)

    expect(screen.getByText(/cargando/i)).toBeInTheDocument()

    resolveListar({ kind: 'ok', data: [cliente], total: 1 })
    await waitFor(() => expect(screen.getByRole('table')).toBeInTheDocument())
  })

  it('en status:"error" muestra el banner con "Reintentar", y click en "Reintentar" vuelve a llamar a cargar — valida AC-10', async () => {
    const listarSpy = vi
      .spyOn(clientesApi, 'listarClientes')
      .mockResolvedValueOnce({ kind: 'error' })
      .mockResolvedValueOnce({ kind: 'ok', data: [cliente], total: 1 })

    const user = userEvent.setup()
    render(<ClientesView />)

    const botonReintentar = await screen.findByRole('button', { name: /reintentar/i })
    expect(botonReintentar).toBeInTheDocument()

    await user.click(botonReintentar)

    await waitFor(() => expect(screen.getByRole('table')).toBeInTheDocument())
    expect(listarSpy).toHaveBeenCalledTimes(2)
  })

  it('en status:"empty" muestra el mensaje de lista vacía junto con el formulario de alta, sin tabla ni paginación', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({ kind: 'ok', data: [], total: 0 })

    render(<ClientesView />)

    expect(await screen.findByText(/no hay clientes registrados/i)).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /dar de alta/i })).toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /siguiente/i })).not.toBeInTheDocument()
  })

  it('click en "Siguiente" de Paginacion invoca irAPagina(page+1) — valida AC-05', async () => {
    const listarSpy = vi
      .spyOn(clientesApi, 'listarClientes')
      .mockResolvedValue({ kind: 'ok', data: [cliente], total: 40 })

    const user = userEvent.setup()
    render(<ClientesView />)

    await waitFor(() => expect(screen.getByRole('table')).toBeInTheDocument())
    await user.click(screen.getByRole('button', { name: /siguiente/i }))

    await waitFor(() => expect(listarSpy).toHaveBeenLastCalledWith(2))
  })

  it('un alta exitosa desde FormularioAltaCliente deja el nuevo cliente visible en la tabla sin recargar la página completa — valida FR-08', async () => {
    vi.spyOn(clientesApi, 'listarClientes')
      .mockResolvedValueOnce({ kind: 'ok', data: [cliente], total: 1 })
      .mockResolvedValueOnce({ kind: 'ok', data: [cliente, nuevoCliente], total: 2 })
    vi.spyOn(clientesApi, 'crearCliente').mockResolvedValue({ kind: 'ok', data: nuevoCliente })

    const user = userEvent.setup()
    render(<ClientesView />)

    await waitFor(() => expect(screen.getByRole('table')).toBeInTheDocument())

    await user.type(screen.getByLabelText(/^nombre$/i), nuevoCliente.nombre)
    await user.type(screen.getByLabelText(/^email$/i), nuevoCliente.email)
    await user.type(screen.getByLabelText(/tel[eé]fono/i), nuevoCliente.telefono)
    await user.click(screen.getByRole('button', { name: /dar de alta|confirmar|crear/i }))

    expect(await screen.findByText('Ana Gómez')).toBeInTheDocument()
    expect(screen.getByText('Juan Pérez')).toBeInTheDocument()
  })
})
