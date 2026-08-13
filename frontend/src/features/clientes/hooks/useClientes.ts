import { useCallback, useRef, useState } from 'react'
import {
  actualizarCliente,
  cambiarEstadoCliente,
  crearCliente,
  listarClientes,
  type Cliente,
} from '../api/clientes'

export type ClientesStatus = 'idle' | 'loading' | 'empty' | 'success' | 'error'

interface ClientesState {
  status: ClientesStatus
  clientes: Cliente[]
  total: number
  page: number
  errorMessage: string | null
}

// Resultado de las acciones de escritura (crear/editar/cambiarEstado): se
// devuelve además de guardarse en el estado del hook, para que los
// componentes de Block 2/3 decidan su propio flujo de UI sin inspeccionar el
// estado global (spec Block 1, "Logic").
export type AccionResult = { ok: true } | { ok: false; message?: string }

const initialState: ClientesState = {
  status: 'idle',
  clientes: [],
  total: 0,
  page: 1,
  errorMessage: null,
}

// Único consumidor de `api/clientes.ts` de toda la feature — ningún
// componente hace `fetch` directo (spec Block 1, "Logic").
export function useClientes() {
  const [state, setState] = useState<ClientesState>(initialState)
  // Página actual guardada en un ref (además del estado) para que `crear`
  // pueda leerla de forma síncrona al disparar el refetch, sin depender de
  // una closure obsoleta de `state.page` — mismo patrón que
  // `codigoAccesoRef` en useHistorialPagos.
  const pageRef = useRef(state.page)

  const cargar = useCallback(async (page = 1) => {
    setState((prev) => ({ ...prev, status: 'loading' }))
    const result = await listarClientes(page)

    if (result.kind === 'error') {
      pageRef.current = page
      setState({ status: 'error', clientes: [], total: 0, page, errorMessage: null })
      return
    }

    pageRef.current = page
    setState({
      status: result.data.length === 0 ? 'empty' : 'success',
      clientes: result.data,
      total: result.total,
      page,
      errorMessage: null,
    })
  }, [])

  // Alias de `cargar` (spec Block 1, "Logic"): no hay búsqueda previa que
  // recordar, a diferencia de `useHistorialPagos` — el listado se carga
  // completo desde el montaje.
  const irAPagina = cargar

  const crear = useCallback(
    async (datos: { nombre: string; email: string; telefono: string }): Promise<AccionResult> => {
      const result = await crearCliente(datos)

      if (result.kind === 'ok') {
        await cargar(pageRef.current)
        return { ok: true }
      }

      if (result.kind === 'validation_error' || result.kind === 'email_duplicado') {
        return { ok: false, message: result.message }
      }

      return { ok: false }
    },
    [cargar],
  )

  const editar = useCallback(
    async (
      id: string,
      datos: { nombre: string; email: string; telefono: string },
    ): Promise<AccionResult> => {
      const result = await actualizarCliente(id, datos)

      if (result.kind === 'ok') {
        const clienteActualizado = result.data
        setState((prev) => ({
          ...prev,
          clientes: prev.clientes.map((c) => (c.id === id ? clienteActualizado : c)),
        }))
        return { ok: true }
      }

      if (result.kind === 'not_found') {
        setState((prev) => ({
          ...prev,
          clientes: prev.clientes.filter((c) => c.id !== id),
        }))
        return { ok: false, message: 'not_found' }
      }

      if (result.kind === 'validation_error' || result.kind === 'email_duplicado') {
        return { ok: false, message: result.message }
      }

      return { ok: false }
    },
    [],
  )

  const cambiarEstado = useCallback(
    async (id: string, estado: Cliente['estado']): Promise<AccionResult> => {
      const result = await cambiarEstadoCliente(id, estado)

      if (result.kind === 'ok') {
        const clienteActualizado = result.data
        setState((prev) => ({
          ...prev,
          clientes: prev.clientes.map((c) => (c.id === id ? clienteActualizado : c)),
        }))
        return { ok: true }
      }

      if (result.kind === 'not_found') {
        setState((prev) => ({
          ...prev,
          clientes: prev.clientes.filter((c) => c.id !== id),
        }))
        return { ok: false, message: 'not_found' }
      }

      return { ok: false }
    },
    [],
  )

  return { ...state, cargar, irAPagina, crear, editar, cambiarEstado }
}
