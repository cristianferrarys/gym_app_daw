import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as pagosApi from '../api/pagos'
import { useHistorialPagos } from './useHistorialPagos'
import type { Pago } from '../api/pagos'

const pago: Pago = {
  id: 'p1',
  monto: 5000,
  fecha_pago: '2026-08-01',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '2026-09-01',
  plan_id: 1,
}

describe('useHistorialPagos', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('buscar transiciona a "success" con pagos', async () => {
    vi.spyOn(pagosApi, 'fetchHistorialPagos').mockResolvedValue({
      kind: 'ok',
      data: [pago],
      total: 1,
    })
    const { result } = renderHook(() => useHistorialPagos())

    expect(result.current.status).toBe('idle')

    act(() => {
      void result.current.buscar('ABC123')
    })
    expect(result.current.status).toBe('loading')

    await waitFor(() => expect(result.current.status).toBe('success'))
    expect(result.current.pagos).toEqual([pago])
    expect(result.current.total).toBe(1)
  })

  it('buscar transiciona a "empty" cuando data está vacía', async () => {
    vi.spyOn(pagosApi, 'fetchHistorialPagos').mockResolvedValue({
      kind: 'ok',
      data: [],
      total: 0,
    })
    const { result } = renderHook(() => useHistorialPagos())

    act(() => {
      void result.current.buscar('ABC123')
    })

    await waitFor(() => expect(result.current.status).toBe('empty'))
  })

  it('buscar transiciona a "not_found"', async () => {
    vi.spyOn(pagosApi, 'fetchHistorialPagos').mockResolvedValue({ kind: 'not_found' })
    const { result } = renderHook(() => useHistorialPagos())

    act(() => {
      void result.current.buscar('NOEXISTE')
    })

    await waitFor(() => expect(result.current.status).toBe('not_found'))
  })

  it('buscar transiciona a "error"', async () => {
    vi.spyOn(pagosApi, 'fetchHistorialPagos').mockResolvedValue({ kind: 'error' })
    const { result } = renderHook(() => useHistorialPagos())

    act(() => {
      void result.current.buscar('ABC123')
    })

    await waitFor(() => expect(result.current.status).toBe('error'))
  })

  it('irAPagina reusa el codigoAcceso de la búsqueda anterior', async () => {
    const fetchSpy = vi
      .spyOn(pagosApi, 'fetchHistorialPagos')
      .mockResolvedValue({ kind: 'ok', data: [pago], total: 30 })
    const { result } = renderHook(() => useHistorialPagos())

    act(() => {
      void result.current.buscar('ABC123')
    })
    await waitFor(() => expect(result.current.status).toBe('success'))

    act(() => {
      void result.current.irAPagina(2)
    })
    await waitFor(() => expect(result.current.page).toBe(2))

    expect(fetchSpy).toHaveBeenLastCalledWith('ABC123', 2)
  })
})
