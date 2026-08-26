import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as clientesApi from '../../clientes/api/clientes'
import * as planesApi from '../../planes/api/planes'
import * as pagosApi from '../api/pagos'
import { usePagos } from './usePagos'
import type { Cliente } from '../../clientes/api/clientes'
import type { Plan } from '../../planes/api/planes'
import type { Pago } from '../api/pagos'

const cliente: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

const plan: Plan = { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 }

const pago: Pago = {
  id: 'p1',
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '2026-09-26',
}

const pagoConClienteDesconocido: Pago = { ...pago, id: 'p2', cliente_id: 'c-desconocido' }

const datosRegistro = {
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo' as const,
  fecha_vencimiento: '2026-09-26',
}

describe('usePagos', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('cargarSelects + cargarPagina cargan pagos, clientes y planes; los mapas de nombre resuelven correctamente y el id ausente no queda en el mapa (fallback en el consumidor) — valida FR-02/FR-03', async () => {
    const listarClientesMock = vi
      .spyOn(clientesApi, 'listarClientes')
      .mockResolvedValue({ kind: 'ok', data: [cliente], total: 1 })
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(pagosApi, 'listarPagos').mockResolvedValue({
      kind: 'ok',
      data: [pago, pagoConClienteDesconocido],
      total: 2,
    })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarSelects()
    })
    await act(async () => {
      await result.current.cargarPagina(1)
    })

    expect(result.current.pagos).toEqual([pago, pagoConClienteDesconocido])
    expect(result.current.total).toBe(2)
    expect(result.current.clientes).toEqual([cliente])
    expect(result.current.planes).toEqual([plan])
    expect(result.current.clienteNombrePorId).toEqual({ c1: 'Juan Pérez' })
    expect(result.current.planNombrePorId).toEqual({ 1: 'Mensual' })
    // El cliente_id ausente no queda en el mapa: FilaPago (Block 3) aplica el
    // fallback `#${id.slice(0,8)}` cuando la clave no existe.
    expect(result.current.clienteNombrePorId['c-desconocido']).toBeUndefined()
    expect(result.current.selectsLoading).toBe(false)
    expect(result.current.selectsError).toBeNull()
    expect(listarClientesMock).toHaveBeenCalledWith(1, pagosApi.CLIENTES_PLANES_SIZE)
  })

  it('cambiarFiltro resetea a page=1 y vuelve a llamar listarPagos con el cliente_id nuevo — valida FR-04', async () => {
    const listarPagosMock = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [], total: 0 })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarPagina(2)
    })
    expect(listarPagosMock).toHaveBeenLastCalledWith(2, undefined)

    await act(async () => {
      await result.current.cambiarFiltro('c1')
    })

    expect(listarPagosMock).toHaveBeenLastCalledWith(1, 'c1')
    expect(result.current.page).toBe(1)
    expect(result.current.clienteFiltro).toBe('c1')
  })

  it('registrar recarga la página actual al tener éxito — valida AC-12', async () => {
    const listarPagosMock = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })
    vi.spyOn(pagosApi, 'registrarPago').mockResolvedValue({ kind: 'ok', pago })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarPagina(3)
    })
    listarPagosMock.mockClear()

    let resultado
    await act(async () => {
      resultado = await result.current.registrar(datosRegistro)
    })

    expect(resultado).toEqual({ ok: true })
    expect(listarPagosMock).toHaveBeenCalledWith(3, undefined)
  })

  it('registrar devuelve ok:false con el mensaje del backend cuando registrarPago resuelve validation_error, sin setear error global — sad path', async () => {
    vi.spyOn(pagosApi, 'listarPagos').mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(pagosApi, 'registrarPago').mockResolvedValue({
      kind: 'validation_error',
      message: 'el cliente no existe',
    })

    const { result } = renderHook(() => usePagos())

    let resultado
    await act(async () => {
      resultado = await result.current.registrar(datosRegistro)
    })

    expect(resultado).toEqual({ ok: false, message: 'el cliente no existe' })
    expect(result.current.error).toBeNull()
  })

  it('registrar setea error y devuelve mensaje derivado cuando registrarPago resuelve network_error, sin recargar — sad path', async () => {
    const listarPagosMock = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(pagosApi, 'registrarPago').mockResolvedValue({ kind: 'network_error' })

    const { result } = renderHook(() => usePagos())
    listarPagosMock.mockClear()

    let resultado
    await act(async () => {
      resultado = await result.current.registrar(datosRegistro)
    })

    expect(resultado).toEqual({
      ok: false,
      message: 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.',
    })
    expect(result.current.error).not.toBeNull()
    expect(listarPagosMock).not.toHaveBeenCalled()
  })

  it('eliminar recarga la página actual al tener éxito — valida AC-12', async () => {
    const listarPagosMock = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(pagosApi, 'eliminarPago').mockResolvedValue({ kind: 'ok' })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarPagina(2)
    })
    listarPagosMock.mockClear()

    let resultado
    await act(async () => {
      resultado = await result.current.eliminar(pago.id)
    })

    expect(resultado).toEqual({ ok: true })
    expect(listarPagosMock).toHaveBeenCalledWith(2, undefined)
  })

  it('eliminar NO modifica el array pagos cuando eliminarPago resuelve not_found — deja que FilaPago/onRefrescar decidan (regresión FEAT-011)', async () => {
    const listarPagosMock = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })
    vi.spyOn(pagosApi, 'eliminarPago').mockResolvedValue({ kind: 'not_found' })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarPagina(1)
    })
    await waitFor(() => expect(result.current.pagos).toEqual([pago]))
    listarPagosMock.mockClear()

    let resultado
    await act(async () => {
      resultado = await result.current.eliminar(pago.id)
    })

    expect(resultado).toEqual({ ok: false, message: 'not_found' })
    // A diferencia de usePlanes.eliminar: acá el hook NO filtra `pagos` en la
    // rama not_found, porque FilaPago (Block 3) reacciona al mismo resultado
    // mostrando "Este pago ya no existe" — si el hook ya lo hubiera sacado del
    // array, la fila se desmontaría antes de pintar el mensaje.
    expect(result.current.pagos).toEqual([pago])
    expect(result.current.total).toBe(1)
    expect(result.current.error).toBeNull()
    expect(listarPagosMock).not.toHaveBeenCalled()
  })

  it('eliminar setea error y no quita el pago cuando eliminarPago resuelve network_error, sin recargar — sad path', async () => {
    const listarPagosMock = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })
    vi.spyOn(pagosApi, 'eliminarPago').mockResolvedValue({ kind: 'network_error' })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarPagina(1)
    })
    await waitFor(() => expect(result.current.pagos).toEqual([pago]))
    listarPagosMock.mockClear()

    let resultado
    await act(async () => {
      resultado = await result.current.eliminar(pago.id)
    })

    expect(resultado).toEqual({
      ok: false,
      message: 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.',
    })
    expect(result.current.error).not.toBeNull()
    expect(result.current.pagos).toEqual([pago])
    expect(listarPagosMock).not.toHaveBeenCalled()
  })

  it('setea selectsError y selectsLoading:false si listarClientes falla, sin tocar los pagos — valida AC-11', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({ kind: 'error' })
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarSelects()
    })

    expect(result.current.selectsError).not.toBeNull()
    expect(result.current.selectsLoading).toBe(false)
    expect(result.current.clientes).toEqual([])
    expect(result.current.planes).toEqual([])
  })

  it('setea selectsError y selectsLoading:false si listarPlanes falla — valida AC-11', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({ kind: 'ok', data: [cliente], total: 1 })
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'network_error' })

    const { result } = renderHook(() => usePagos())

    await act(async () => {
      await result.current.cargarSelects()
    })

    expect(result.current.selectsError).not.toBeNull()
    expect(result.current.selectsLoading).toBe(false)
    expect(result.current.clientes).toEqual([])
    expect(result.current.planes).toEqual([])
  })
})
