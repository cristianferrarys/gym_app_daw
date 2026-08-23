import { useCallback, useState } from 'react'
import {
  actualizarPlan,
  crearPlan,
  eliminarPlan,
  listarPlanes,
  type Plan,
} from '../api/planes'

interface PlanesState {
  planes: Plan[]
  total: number
  loading: boolean
  error: string | null
}

// Resultado de las acciones de escritura (crear/actualizar/eliminar): se
// devuelve además de guardarse en el estado del hook, para que los
// componentes de Block 2/3 decidan su propio flujo de UI (mensaje inline,
// conservar datos del formulario, etc.) sin inspeccionar el estado global —
// mismo patrón que `AccionResult` en `useClientes`.
export type AccionResult = { ok: true } | { ok: false; message?: string }

const initialState: PlanesState = {
  planes: [],
  total: 0,
  loading: false,
  error: null,
}

// Deriva un mensaje de error apto para UI a partir del `kind` de un result
// type de `api/planes.ts`, sin filtrar detalles internos (spec Block 1,
// "Logic").
function mensajeDeError(kind: 'network_error' | 'unknown_error'): string {
  if (kind === 'network_error') {
    return 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.'
  }
  return 'Ocurrió un error inesperado. Intentá de nuevo.'
}

// Único consumidor de `api/planes.ts` de toda la feature — ningún componente
// hace `fetch` directo (spec Block 1, "Logic").
export function usePlanes() {
  const [state, setState] = useState<PlanesState>(initialState)

  const recargar = useCallback(async () => {
    setState((prev) => ({ ...prev, loading: true, error: null }))
    const result = await listarPlanes()

    if (result.kind === 'ok') {
      setState({ planes: result.data, total: result.total, loading: false, error: null })
      return
    }

    setState((prev) => ({ ...prev, loading: false, error: mensajeDeError(result.kind) }))
  }, [])

  const crear = useCallback(
    async (datos: { nombre: string; precio: number; duracion_dias: number }): Promise<AccionResult> => {
      const result = await crearPlan(datos)

      if (result.kind === 'ok') {
        // El plan agregado al estado es siempre el que devuelve el backend
        // (fuente de verdad), nunca `datos` — mitiga el riesgo documentado en
        // el PRD de que el id quede desincronizado.
        const planCreado = result.plan
        setState((prev) => ({
          ...prev,
          planes: [...prev.planes, planCreado],
          total: prev.total + 1,
        }))
        return { ok: true }
      }

      if (result.kind === 'validation_error') {
        return { ok: false, message: result.message }
      }

      setState((prev) => ({ ...prev, error: mensajeDeError(result.kind) }))
      return { ok: false, message: mensajeDeError(result.kind) }
    },
    [],
  )

  const actualizar = useCallback(
    async (
      id: number,
      datos: { nombre: string; precio: number; duracion_dias: number },
    ): Promise<AccionResult> => {
      const result = await actualizarPlan(id, datos)

      if (result.kind === 'ok') {
        // Reemplaza el plan editado por la respuesta del backend, nunca por
        // `datos` (mismo criterio que `crear`).
        const planActualizado = result.plan
        setState((prev) => ({
          ...prev,
          planes: prev.planes.map((p) => (p.id === id ? planActualizado : p)),
        }))
        return { ok: true }
      }

      if (result.kind === 'not_found') {
        setState((prev) => ({
          ...prev,
          planes: prev.planes.filter((p) => p.id !== id),
        }))
        return { ok: false, message: 'not_found' }
      }

      if (result.kind === 'validation_error') {
        return { ok: false, message: result.message }
      }

      setState((prev) => ({ ...prev, error: mensajeDeError(result.kind) }))
      return { ok: false, message: mensajeDeError(result.kind) }
    },
    [],
  )

  const eliminar = useCallback(async (id: number): Promise<AccionResult> => {
    const result = await eliminarPlan(id)

    if (result.kind === 'ok' || result.kind === 'not_found') {
      setState((prev) => ({
        ...prev,
        planes: prev.planes.filter((p) => p.id !== id),
      }))
      return result.kind === 'ok' ? { ok: true } : { ok: false, message: 'not_found' }
    }

    setState((prev) => ({ ...prev, error: mensajeDeError(result.kind) }))
    return { ok: false, message: mensajeDeError(result.kind) }
  }, [])

  return { ...state, crear, actualizar, eliminar, recargar }
}
