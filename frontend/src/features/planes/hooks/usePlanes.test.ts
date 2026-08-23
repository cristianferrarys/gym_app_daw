import { act, renderHook, waitFor } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as planesApi from '../api/planes'
import { usePlanes } from './usePlanes'
import type { Plan } from '../api/planes'

const plan: Plan = { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 }
const planDesdeBackend: Plan = { id: 1, nombre: 'Mensual (backend)', precio: 16000, duracion_dias: 31 }

const datosLocales = { nombre: 'Mensual (form local)', precio: 1, duracion_dias: 1 }

describe('usePlanes', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('crear/actualizar reemplazan el estado con la respuesta del backend, no con los datos locales', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(planesApi, 'crearPlan').mockResolvedValue({ kind: 'ok', plan: planDesdeBackend })
    vi.spyOn(planesApi, 'actualizarPlan').mockResolvedValue({ kind: 'ok', plan: planDesdeBackend })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.crear(datosLocales)
    })

    // El plan agregado al estado es el que devolvió el backend, no `datosLocales`.
    expect(result.current.planes).toEqual([planDesdeBackend])
    expect(result.current.planes[0]).not.toEqual(expect.objectContaining(datosLocales))

    await act(async () => {
      await result.current.actualizar(plan.id, datosLocales)
    })

    expect(result.current.planes).toEqual([planDesdeBackend])
    expect(result.current.planes[0]).not.toEqual(expect.objectContaining(datosLocales))
  })

  it('eliminar quita el plan del estado tras una respuesta ok del backend', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'eliminarPlan').mockResolvedValue({ kind: 'ok' })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.recargar()
    })
    await waitFor(() => expect(result.current.planes).toEqual([plan]))

    await act(async () => {
      await result.current.eliminar(plan.id)
    })

    expect(result.current.planes).toEqual([])
  })

  it('setea error sin lanzar excepción cuando una operación resuelve un kind de error — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'network_error' })

    const { result } = renderHook(() => usePlanes())

    await expect(
      act(async () => {
        await result.current.recargar()
      }),
    ).resolves.not.toThrow()

    await waitFor(() => expect(result.current.error).not.toBeNull())
    expect(result.current.loading).toBe(false)
    expect(result.current.planes).toEqual([])
  })

  it('crear devuelve ok:false con el mensaje del backend cuando crearPlan resuelve validation_error — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(planesApi, 'crearPlan').mockResolvedValue({
      kind: 'validation_error',
      message: 'El nombre ya está en uso',
    })

    const { result } = renderHook(() => usePlanes())

    let resultado
    await act(async () => {
      resultado = await result.current.crear(datosLocales)
    })

    expect(resultado).toEqual({ ok: false, message: 'El nombre ya está en uso' })
    // validation_error no es un error global del hook: la vista debe poder
    // mostrarlo inline sin bloquear el resto de la UI (AC-05).
    expect(result.current.error).toBeNull()
    expect(result.current.planes).toEqual([])
  })

  it('crear devuelve ok:false con mensaje derivado y setea error cuando crearPlan resuelve network_error/unknown_error — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(planesApi, 'crearPlan').mockResolvedValue({ kind: 'network_error' })

    const { result } = renderHook(() => usePlanes())

    let resultado
    await act(async () => {
      resultado = await result.current.crear(datosLocales)
    })

    expect(resultado).toEqual({
      ok: false,
      message: 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.',
    })
    expect(result.current.error).not.toBeNull()
    expect(result.current.planes).toEqual([])
  })

  it('actualizar quita el plan del estado y devuelve message:"not_found" cuando actualizarPlan resuelve not_found — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'actualizarPlan').mockResolvedValue({ kind: 'not_found' })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.recargar()
    })
    await waitFor(() => expect(result.current.planes).toEqual([plan]))

    let resultado
    await act(async () => {
      resultado = await result.current.actualizar(plan.id, datosLocales)
    })

    expect(resultado).toEqual({ ok: false, message: 'not_found' })
    expect(result.current.planes).toEqual([])
  })

  it('actualizar devuelve ok:false con el mensaje del backend cuando actualizarPlan resuelve validation_error — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'actualizarPlan').mockResolvedValue({
      kind: 'validation_error',
      message: 'La duración debe ser mayor a 0',
    })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.recargar()
    })
    await waitFor(() => expect(result.current.planes).toEqual([plan]))

    let resultado
    await act(async () => {
      resultado = await result.current.actualizar(plan.id, datosLocales)
    })

    expect(resultado).toEqual({ ok: false, message: 'La duración debe ser mayor a 0' })
    // El plan queda como estaba — el error de validación no lo borra ni lo pisa.
    expect(result.current.planes).toEqual([plan])
    expect(result.current.error).toBeNull()
  })

  it('actualizar devuelve ok:false con mensaje derivado y setea error cuando actualizarPlan resuelve network_error/unknown_error — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'actualizarPlan').mockResolvedValue({ kind: 'unknown_error' })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.recargar()
    })
    await waitFor(() => expect(result.current.planes).toEqual([plan]))

    let resultado
    await act(async () => {
      resultado = await result.current.actualizar(plan.id, datosLocales)
    })

    expect(resultado).toEqual({
      ok: false,
      message: 'Ocurrió un error inesperado. Intentá de nuevo.',
    })
    expect(result.current.error).not.toBeNull()
    expect(result.current.planes).toEqual([plan])
  })

  it('eliminar quita el plan del estado y devuelve message:"not_found" cuando eliminarPlan resuelve not_found — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'eliminarPlan').mockResolvedValue({ kind: 'not_found' })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.recargar()
    })
    await waitFor(() => expect(result.current.planes).toEqual([plan]))

    let resultado
    await act(async () => {
      resultado = await result.current.eliminar(plan.id)
    })

    expect(resultado).toEqual({ ok: false, message: 'not_found' })
    expect(result.current.planes).toEqual([])
  })

  it('eliminar devuelve ok:false con mensaje derivado y setea error cuando eliminarPlan resuelve network_error/unknown_error — sad path', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'eliminarPlan').mockResolvedValue({ kind: 'network_error' })

    const { result } = renderHook(() => usePlanes())

    await act(async () => {
      await result.current.recargar()
    })
    await waitFor(() => expect(result.current.planes).toEqual([plan]))

    let resultado
    await act(async () => {
      resultado = await result.current.eliminar(plan.id)
    })

    expect(resultado).toEqual({
      ok: false,
      message: 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.',
    })
    expect(result.current.error).not.toBeNull()
    // El plan no se quita del estado ante un error de red — solo ante ok/not_found.
    expect(result.current.planes).toEqual([plan])
  })
})
