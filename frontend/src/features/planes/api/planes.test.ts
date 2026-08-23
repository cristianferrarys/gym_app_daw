import { afterEach, describe, expect, it, vi } from 'vitest'
import { actualizarPlan, crearPlan, eliminarPlan, listarPlanes } from './planes'
import type { Plan } from './planes'

function jsonResponse(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const plan: Plan = {
  id: 1,
  nombre: 'Mensual',
  precio: 15000,
  duracion_dias: 30,
}

const datosValidos = { nombre: 'Mensual', precio: 15000, duracion_dias: 30 }

describe('listarPlanes', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", data, total} con un listado no vacío — valida AC-02', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: [plan], total: 1 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await listarPlanes()

    expect(result).toEqual({ kind: 'ok', data: [plan], total: 1 })
  })
})

describe('crearPlan', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", plan} en 201 — valida AC-01', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: plan, total: 0 }, 201))
    vi.stubGlobal('fetch', fetchMock)

    const result = await crearPlan(datosValidos)

    expect(result).toEqual({ kind: 'ok', plan })
  })

  it('devuelve {kind:"validation_error", message} en 400 — valida AC-05', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'VALIDATION_ERROR', message: 'datos inválidos' } }, 400),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await crearPlan(datosValidos)

    expect(result).toEqual({ kind: 'validation_error', message: 'datos inválidos' })
  })
})

describe('actualizarPlan', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", plan} en 200 — valida AC-03', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: plan, total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarPlan(plan.id, datosValidos)

    expect(result).toEqual({ kind: 'ok', plan })
  })

  it('devuelve {kind:"not_found"} en 404 — valida AC-06', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'PLAN_NOT_FOUND', message: 'no existe' } }, 404),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarPlan(plan.id, datosValidos)

    expect(result).toEqual({ kind: 'not_found' })
  })

  it('devuelve {kind:"validation_error", message} en 400 — valida AC-05', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'VALIDATION_ERROR', message: 'datos inválidos' } }, 400),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarPlan(plan.id, datosValidos)

    expect(result).toEqual({ kind: 'validation_error', message: 'datos inválidos' })
  })
})

describe('eliminarPlan', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok"} en 200 — valida AC-04', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(null, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await eliminarPlan(plan.id)

    expect(result).toEqual({ kind: 'ok' })
  })

  it('devuelve {kind:"not_found"} en 404 — valida AC-06', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'PLAN_NOT_FOUND', message: 'no existe' } }, 404),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await eliminarPlan(plan.id)

    expect(result).toEqual({ kind: 'not_found' })
  })
})

describe('encodeURIComponent en las rutas con :id', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('actualizarPlan codifica el id en la URL — valida NFR-04', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: plan, total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    await actualizarPlan(plan.id, datosValidos)

    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain(`/planes/${encodeURIComponent(String(plan.id))}`)
  })

  it('eliminarPlan codifica el id en la URL — valida NFR-04', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(null, 200))
    vi.stubGlobal('fetch', fetchMock)

    await eliminarPlan(plan.id)

    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain(`/planes/${encodeURIComponent(String(plan.id))}`)
  })
})

describe('errores de red', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"network_error"} cuando fetch rechaza — valida AC-07', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network down')))

    expect(await listarPlanes()).toEqual({ kind: 'network_error' })
    expect(await crearPlan(datosValidos)).toEqual({ kind: 'network_error' })
    expect(await actualizarPlan(plan.id, datosValidos)).toEqual({ kind: 'network_error' })
    expect(await eliminarPlan(plan.id)).toEqual({ kind: 'network_error' })
  })

  it('devuelve {kind:"unknown_error"} cuando la respuesta no es JSON parseable', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      new Response('no es json', { status: 200, headers: { 'Content-Type': 'application/json' } }),
    )
    vi.stubGlobal('fetch', fetchMock)

    expect(await listarPlanes()).toEqual({ kind: 'unknown_error' })
  })
})
