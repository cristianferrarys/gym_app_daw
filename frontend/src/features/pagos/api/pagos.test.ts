import { afterEach, describe, expect, it, vi } from 'vitest'
import { eliminarPago, listarPagos, registrarPago } from './pagos'
import type { Pago } from './pagos'

function jsonResponse(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const pago: Pago = {
  id: 'p1',
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '2026-09-26',
}

const datosValidos = {
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo' as const,
  fecha_vencimiento: '2026-09-26',
}

describe('listarPagos', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", data, total} sin filtro — valida AC-03', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: [pago], total: 1 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await listarPagos(1)

    expect(result).toEqual({ kind: 'ok', data: [pago], total: 1 })
    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain('page=1')
    expect(calledUrl).toContain('size=20')
    expect(calledUrl).not.toContain('cliente_id')
  })

  it('devuelve {kind:"ok", data, total} y agrega cliente_id codificado — valida AC-04/NFR-04', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: [pago], total: 1 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await listarPagos(1, 'ab/c d')

    expect(result).toEqual({ kind: 'ok', data: [pago], total: 1 })
    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain(`cliente_id=${encodeURIComponent('ab/c d')}`)
  })

  it('devuelve {kind:"network_error"} cuando fetch rechaza', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network down')))

    expect(await listarPagos(1)).toEqual({ kind: 'network_error' })
  })

  it('devuelve {kind:"unknown_error"} en un status inesperado', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock)

    expect(await listarPagos(1)).toEqual({ kind: 'unknown_error' })
  })
})

describe('registrarPago', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", pago} en 201 — valida AC-02', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: pago }, 201))
    vi.stubGlobal('fetch', fetchMock)

    const result = await registrarPago(datosValidos)

    expect(result).toEqual({ kind: 'ok', pago })
  })

  it('devuelve {kind:"validation_error", message} en 400 — valida AC-08', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'VALIDATION_ERROR', message: 'datos inválidos' } }, 400),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await registrarPago(datosValidos)

    expect(result).toEqual({ kind: 'validation_error', message: 'datos inválidos' })
  })

  it('devuelve {kind:"network_error"} cuando fetch rechaza — valida AC-10', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network down')))

    expect(await registrarPago(datosValidos)).toEqual({ kind: 'network_error' })
  })

  it('devuelve {kind:"unknown_error"} en un status inesperado', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock)

    expect(await registrarPago(datosValidos)).toEqual({ kind: 'unknown_error' })
  })
})

describe('eliminarPago', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok"} en 200 — valida AC-06', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(null, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await eliminarPago(pago.id)

    expect(result).toEqual({ kind: 'ok' })
  })

  it('devuelve {kind:"not_found"} en 404 — valida AC-09', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'PAGO_NOT_FOUND', message: 'no existe' } }, 404),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await eliminarPago(pago.id)

    expect(result).toEqual({ kind: 'not_found' })
  })

  it('devuelve {kind:"network_error"} cuando fetch rechaza — valida AC-10', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network down')))

    expect(await eliminarPago(pago.id)).toEqual({ kind: 'network_error' })
  })

  it('devuelve {kind:"unknown_error"} en un status inesperado', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock)

    expect(await eliminarPago(pago.id)).toEqual({ kind: 'unknown_error' })
  })

  it('codifica el id en la URL — valida NFR-04', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(null, 200))
    vi.stubGlobal('fetch', fetchMock)

    const trickyId = 'ab/c?d e'
    await eliminarPago(trickyId)

    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain(encodeURIComponent(trickyId))
    expect(calledUrl).not.toContain(trickyId)
  })
})
