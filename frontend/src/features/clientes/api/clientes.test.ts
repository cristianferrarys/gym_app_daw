import { afterEach, describe, expect, it, vi } from 'vitest'
import {
  actualizarCliente,
  cambiarEstadoCliente,
  crearCliente,
  listarClientes,
} from './clientes'
import type { Cliente } from './clientes'

function jsonResponse(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

const cliente: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

const datosValidos = { nombre: 'Juan Pérez', email: 'juan@mail.com', telefono: '1122334455' }

describe('crearCliente', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", data} en 201 — valida AC-01', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: cliente, total: 0 }, 201))
    vi.stubGlobal('fetch', fetchMock)

    const result = await crearCliente(datosValidos)

    expect(result).toEqual({ kind: 'ok', data: cliente })
  })

  it('devuelve {kind:"email_duplicado", message} en 409 — valida AC-02', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'EMAIL_DUPLICADO', message: 'el email ya está en uso' } }, 409),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await crearCliente(datosValidos)

    expect(result).toEqual({ kind: 'email_duplicado', message: 'el email ya está en uso' })
  })

  it('devuelve {kind:"validation_error", message} en 400', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'VALIDATION_ERROR', message: 'datos inválidos' } }, 400),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await crearCliente(datosValidos)

    expect(result).toEqual({ kind: 'validation_error', message: 'datos inválidos' })
  })

  it('devuelve {kind:"error"} en 500 y en fallo de red — valida AC-10', async () => {
    const fetchMock500 = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock500)
    expect(await crearCliente(datosValidos)).toEqual({ kind: 'error' })

    const fetchMockRed = vi.fn().mockRejectedValue(new Error('network down'))
    vi.stubGlobal('fetch', fetchMockRed)
    expect(await crearCliente(datosValidos)).toEqual({ kind: 'error' })
  })
})

describe('listarClientes', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", data, total} en 200 con page/size=20 en la URL — valida AC-04', async () => {
    const body = { data: [cliente], total: 1 }
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse(body, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await listarClientes(2)

    expect(result).toEqual({ kind: 'ok', data: body.data, total: 1 })
    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain('page=2')
    expect(calledUrl).toContain('size=20')
  })

  it('sin segundo argumento sigue enviando size=20 — regresión de FEAT-006/007', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: [], total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    await listarClientes(1)

    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain('size=20')
  })

  it('con un segundo argumento explícito envía ese size en la URL — valida NFR-06 (FEAT-011)', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: [], total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    await listarClientes(1, 100)

    const calledUrl = fetchMock.mock.calls[0][0] as string
    expect(calledUrl).toContain('page=1')
    expect(calledUrl).toContain('size=100')
  })

  it('devuelve {kind:"error"} en 500 y en fallo de red', async () => {
    const fetchMock500 = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock500)
    expect(await listarClientes(1)).toEqual({ kind: 'error' })

    const fetchMockRed = vi.fn().mockRejectedValue(new Error('network down'))
    vi.stubGlobal('fetch', fetchMockRed)
    expect(await listarClientes(1)).toEqual({ kind: 'error' })
  })
})

describe('actualizarCliente', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", data} en 200 — valida AC-06', async () => {
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: cliente, total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarCliente(cliente.id, datosValidos)

    expect(result).toEqual({ kind: 'ok', data: cliente })
  })

  it('devuelve {kind:"not_found"} en 404 — valida AC-07', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'CLIENTE_NOT_FOUND', message: 'no existe' } }, 404),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarCliente(cliente.id, datosValidos)

    expect(result).toEqual({ kind: 'not_found' })
  })

  it('devuelve {kind:"email_duplicado", message} en 409', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'EMAIL_DUPLICADO', message: 'el email ya está en uso' } }, 409),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarCliente(cliente.id, datosValidos)

    expect(result).toEqual({ kind: 'email_duplicado', message: 'el email ya está en uso' })
  })

  it('devuelve {kind:"validation_error", message} en 400', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'VALIDATION_ERROR', message: 'datos inválidos' } }, 400),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await actualizarCliente(cliente.id, datosValidos)

    expect(result).toEqual({ kind: 'validation_error', message: 'datos inválidos' })
  })

  it('devuelve {kind:"error"} en 500 y en fallo de red', async () => {
    const fetchMock500 = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock500)
    expect(await actualizarCliente(cliente.id, datosValidos)).toEqual({ kind: 'error' })

    const fetchMockRed = vi.fn().mockRejectedValue(new Error('network down'))
    vi.stubGlobal('fetch', fetchMockRed)
    expect(await actualizarCliente(cliente.id, datosValidos)).toEqual({ kind: 'error' })
  })
})

describe('cambiarEstadoCliente', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('devuelve {kind:"ok", data} en 200 — valida AC-08', async () => {
    const clienteMoroso = { ...cliente, estado: 'moroso' as const }
    const fetchMock = vi.fn().mockResolvedValue(jsonResponse({ data: clienteMoroso, total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMock)

    const result = await cambiarEstadoCliente(cliente.id, 'moroso')

    expect(result).toEqual({ kind: 'ok', data: clienteMoroso })
  })

  it('devuelve {kind:"not_found"} en 404 — valida AC-07', async () => {
    const fetchMock = vi.fn().mockResolvedValue(
      jsonResponse({ error: { code: 'CLIENTE_NOT_FOUND', message: 'no existe' } }, 404),
    )
    vi.stubGlobal('fetch', fetchMock)

    const result = await cambiarEstadoCliente(cliente.id, 'moroso')

    expect(result).toEqual({ kind: 'not_found' })
  })

  it('devuelve {kind:"error"} en 500 y en fallo de red', async () => {
    const fetchMock500 = vi.fn().mockResolvedValue(jsonResponse({}, 500))
    vi.stubGlobal('fetch', fetchMock500)
    expect(await cambiarEstadoCliente(cliente.id, 'moroso')).toEqual({ kind: 'error' })

    const fetchMockRed = vi.fn().mockRejectedValue(new Error('network down'))
    vi.stubGlobal('fetch', fetchMockRed)
    expect(await cambiarEstadoCliente(cliente.id, 'moroso')).toEqual({ kind: 'error' })
  })
})

describe('encodeURIComponent en las rutas con :id', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('actualizarCliente y cambiarEstadoCliente codifican el id en la URL', async () => {
    const trickyId = 'ab/c?d e'

    const fetchMockPut = vi.fn().mockResolvedValue(jsonResponse({ data: cliente, total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMockPut)
    await actualizarCliente(trickyId, datosValidos)
    const putUrl = fetchMockPut.mock.calls[0][0] as string
    expect(putUrl).toContain(encodeURIComponent(trickyId))
    expect(putUrl).not.toContain(trickyId)

    const fetchMockPatch = vi.fn().mockResolvedValue(jsonResponse({ data: cliente, total: 0 }, 200))
    vi.stubGlobal('fetch', fetchMockPatch)
    await cambiarEstadoCliente(trickyId, 'moroso')
    const patchUrl = fetchMockPatch.mock.calls[0][0] as string
    expect(patchUrl).toContain(encodeURIComponent(trickyId))
    expect(patchUrl).not.toContain(trickyId)
  })
})
