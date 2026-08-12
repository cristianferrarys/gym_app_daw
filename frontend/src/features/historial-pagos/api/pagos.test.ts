import { afterEach, describe, expect, it, vi } from 'vitest'
import { fetchHistorialPagos } from './pagos'

function jsonResponse(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

describe('fetchHistorialPagos', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind: "ok", data, total} cuando la respuesta es 200', async () => {
    const body = {
      data: [
        {
          id: 'p1',
          monto: 5000,
          fecha_pago: '2026-08-01',
          metodo_pago: 'efectivo',
          fecha_vencimiento: '2026-09-01',
          plan_id: 1,
        },
      ],
      total: 1,
    }
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(body, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await fetchHistorialPagos('ABC123', 1)

    expect(result).toEqual({ kind: 'ok', data: body.data, total: 1 })
  })

  it('devuelve {kind: "not_found"} cuando la respuesta es 404', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({}, 404))
    vi.stubGlobal('fetch', fetchMock)

    const result = await fetchHistorialPagos('NOEXISTE', 1)

    expect(result).toEqual({ kind: 'not_found' })
  })

  it('devuelve {kind: "error"} cuando la respuesta es 500', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock)

    const result = await fetchHistorialPagos('ABC123', 1)

    expect(result).toEqual({ kind: 'error' })
  })

  it('devuelve {kind: "error"} cuando fetch rechaza la promesa (error de red)', async () => {
    const fetchMock = vi.fn().mockRejectedValue(new Error('network down'))
    vi.stubGlobal('fetch', fetchMock)

    const result = await fetchHistorialPagos('ABC123', 1)

    expect(result).toEqual({ kind: 'error' })
  })

  it('codifica el codigo de acceso con encodeURIComponent en la URL', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: [], total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    await fetchHistorialPagos('AB /C?1', 2)

    expect(fetchMock).toHaveBeenCalledTimes(1)
    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain(encodeURIComponent('AB /C?1'))
    expect(calledUrl).not.toContain('AB /C?1')
    expect(calledUrl).toContain('page=2')
  })
})
