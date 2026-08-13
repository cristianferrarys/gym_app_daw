import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as clientesApi from '../api/clientes'
import { useClientes } from './useClientes'
import type { Cliente } from '../api/clientes'

const cliente: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

const otroCliente: Cliente = {
  id: 'c2',
  nombre: 'Ana Gómez',
  email: 'ana@mail.com',
  telefono: '1133445566',
  codigo_acceso: 'DEF456',
  estado: 'activo',
}

const datosValidos = { nombre: 'Juan Pérez', email: 'juan@mail.com', telefono: '1122334455' }

describe('useClientes', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('cargar(1) transiciona idle → loading → success y guarda clientes/total — valida AC-04', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente],
      total: 1,
    })
    const { result } = renderHook(() => useClientes())

    expect(result.current.status).toBe('idle')

    act(() => {
      void result.current.cargar(1)
    })
    expect(result.current.status).toBe('loading')

    await waitFor(() => expect(result.current.status).toBe('success'))
    expect(result.current.clientes).toEqual([cliente])
    expect(result.current.total).toBe(1)
  })

  it('cargar(1) transiciona a status:"empty" cuando data viene vacío', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [],
      total: 0,
    })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })

    await waitFor(() => expect(result.current.status).toBe('empty'))
  })

  it('irAPagina(2) llama a listarClientes con page=2 y reemplaza clientes — valida AC-05', async () => {
    const listarSpy = vi
      .spyOn(clientesApi, 'listarClientes')
      .mockResolvedValueOnce({ kind: 'ok', data: [cliente], total: 30 })
      .mockResolvedValueOnce({ kind: 'ok', data: [otroCliente], total: 30 })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    act(() => {
      void result.current.irAPagina(2)
    })
    await waitFor(() => expect(result.current.page).toBe(2))

    expect(listarSpy).toHaveBeenLastCalledWith(2)
    expect(result.current.clientes).toEqual([otroCliente])
  })

  it('crear(datos) en éxito dispara un refetch de la página actual — valida FR-08', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente],
      total: 1,
    })
    const crearSpy = vi.spyOn(clientesApi, 'crearCliente').mockResolvedValue({
      kind: 'ok',
      data: otroCliente,
    })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    let accionResult: { ok: boolean; message?: string } | undefined
    await act(async () => {
      accionResult = await result.current.crear(datosValidos)
    })

    expect(crearSpy).toHaveBeenCalledWith(datosValidos)
    expect(accionResult).toEqual({ ok: true })
    expect(clientesApi.listarClientes).toHaveBeenLastCalledWith(1)
  })

  it('crear(datos) en error devuelve {ok:false, message} sin modificar clientes', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente],
      total: 1,
    })
    vi.spyOn(clientesApi, 'crearCliente').mockResolvedValue({
      kind: 'email_duplicado',
      message: 'el email ya está en uso',
    })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    let accionResult: { ok: boolean; message?: string } | undefined
    await act(async () => {
      accionResult = await result.current.crear(datosValidos)
    })

    expect(accionResult).toEqual({ ok: false, message: 'el email ya está en uso' })
    expect(result.current.clientes).toEqual([cliente])
  })

  it('editar(id, datos) en éxito reemplaza esa fila en clientes sin refetch completo — valida AC-06', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente, otroCliente],
      total: 2,
    })
    const clienteEditado = { ...cliente, nombre: 'Juan P. Editado' }
    const editarSpy = vi.spyOn(clientesApi, 'actualizarCliente').mockResolvedValue({
      kind: 'ok',
      data: clienteEditado,
    })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    let accionResult: { ok: boolean; message?: string } | undefined
    await act(async () => {
      accionResult = await result.current.editar(cliente.id, datosValidos)
    })

    expect(editarSpy).toHaveBeenCalledWith(cliente.id, datosValidos)
    expect(accionResult).toEqual({ ok: true })
    expect(result.current.clientes).toEqual([clienteEditado, otroCliente])
    // Sin refetch completo: listarClientes solo se llamó en la carga inicial.
    expect(clientesApi.listarClientes).toHaveBeenCalledTimes(1)
  })

  it('editar(id, datos) en not_found quita esa fila de clientes — valida AC-07', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente, otroCliente],
      total: 2,
    })
    vi.spyOn(clientesApi, 'actualizarCliente').mockResolvedValue({ kind: 'not_found' })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    let accionResult: { ok: boolean; message?: string } | undefined
    await act(async () => {
      accionResult = await result.current.editar(cliente.id, datosValidos)
    })

    expect(accionResult).toEqual({ ok: false, message: 'not_found' })
    expect(result.current.clientes).toEqual([otroCliente])
  })

  it('cambiarEstado(id, estado) en éxito reemplaza esa fila — valida AC-08', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente, otroCliente],
      total: 2,
    })
    const clienteMoroso = { ...cliente, estado: 'moroso' as const }
    const cambiarSpy = vi.spyOn(clientesApi, 'cambiarEstadoCliente').mockResolvedValue({
      kind: 'ok',
      data: clienteMoroso,
    })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    let accionResult: { ok: boolean; message?: string } | undefined
    await act(async () => {
      accionResult = await result.current.cambiarEstado(cliente.id, 'moroso')
    })

    expect(cambiarSpy).toHaveBeenCalledWith(cliente.id, 'moroso')
    expect(accionResult).toEqual({ ok: true })
    expect(result.current.clientes).toEqual([clienteMoroso, otroCliente])
  })

  it('cambiarEstado(id, estado) en not_found quita esa fila — valida AC-07', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
      kind: 'ok',
      data: [cliente, otroCliente],
      total: 2,
    })
    vi.spyOn(clientesApi, 'cambiarEstadoCliente').mockResolvedValue({ kind: 'not_found' })
    const { result } = renderHook(() => useClientes())

    act(() => {
      void result.current.cargar(1)
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    let accionResult: { ok: boolean; message?: string } | undefined
    await act(async () => {
      accionResult = await result.current.cambiarEstado(cliente.id, 'moroso')
    })

    expect(accionResult).toEqual({ ok: false, message: 'not_found' })
    expect(result.current.clientes).toEqual([otroCliente])
  })
})
