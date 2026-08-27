import { useCallback, useRef, useState } from 'react'
import { listarClientes, type Cliente } from '../../clientes/api/clientes'
import { listarPlanes, type Plan } from '../../planes/api/planes'
import {
  CLIENTES_PLANES_SIZE,
  eliminarPago,
  listarPagos,
  registrarPago,
  type Pago,
} from '../api/pagos'

interface PagosState {
  pagos: Pago[]
  total: number
  page: number
  clienteFiltro: string | null
  loading: boolean
  error: string | null
}

interface SelectsState {
  clientes: Cliente[]
  planes: Plan[]
  // Mapas derivados con Object.fromEntries, para que FilaPago (Block 3)
  // resuelva nombres sin recibir los arrays completos. Un cliente_id/plan_id
  // ausente del mapa (cliente/plan fuera de los primeros
  // CLIENTES_PLANES_SIZE, riesgo aceptado en el PRD) simplemente no tiene
  // clave — el fallback `#${id.slice(0,8)}` vive en el consumidor (spec
  // Block 1/3, "Logic").
  clienteNombrePorId: Record<string, string>
  planNombrePorId: Record<number, string>
  selectsLoading: boolean
  selectsError: string | null
}

// Resultado de las acciones de escritura (registrar/eliminar): se devuelve
// además de guardarse en el estado del hook, para que los componentes de
// Block 2/3 decidan su propio flujo de UI sin inspeccionar el estado global —
// mismo patrón que `AccionResult` en `usePlanes`/`useClientes`.
export type AccionResult = { ok: true } | { ok: false; message?: string }

const initialPagosState: PagosState = {
  pagos: [],
  total: 0,
  page: 1,
  clienteFiltro: null,
  loading: false,
  error: null,
}

const initialSelectsState: SelectsState = {
  clientes: [],
  planes: [],
  clienteNombrePorId: {},
  planNombrePorId: {},
  selectsLoading: false,
  selectsError: null,
}

// Deriva un mensaje de error apto para UI a partir del `kind` de un result
// type de `api/pagos.ts`, sin filtrar detalles internos — mismo criterio que
// `mensajeDeError` en `usePlanes`.
function mensajeDeError(kind: 'network_error' | 'unknown_error'): string {
  if (kind === 'network_error') {
    return 'No se pudo conectar con el servidor. Verificá tu conexión e intentá de nuevo.'
  }
  return 'Ocurrió un error inesperado. Intentá de nuevo.'
}

// Único consumidor de `api/pagos.ts` y de `listarClientes`/`listarPlanes` de
// toda la feature — ningún componente de Block 2/3 hace `fetch` directo
// (spec Block 1, "Logic").
export function usePagos() {
  const [pagosState, setPagosState] = useState<PagosState>(initialPagosState)
  const [selectsState, setSelectsState] = useState<SelectsState>(initialSelectsState)

  // Página y filtro actuales guardados en refs (además del estado) para que
  // `registrar`/`eliminar` los relean de forma síncrona al recargar la
  // página actual, sin depender de una closure obsoleta — mismo patrón que
  // `pageRef` en `useClientes`.
  const pageRef = useRef(pagosState.page)
  const clienteFiltroRef = useRef(pagosState.clienteFiltro)

  const cargarSelects = useCallback(async () => {
    setSelectsState((prev) => ({ ...prev, selectsLoading: true, selectsError: null }))

    const [clientesResult, planesResult] = await Promise.all([
      listarClientes(1, CLIENTES_PLANES_SIZE),
      listarPlanes(),
    ])

    if (clientesResult.kind !== 'ok' || planesResult.kind !== 'ok') {
      setSelectsState((prev) => ({
        ...prev,
        selectsLoading: false,
        selectsError: 'No se pudieron cargar los clientes o los planes. Intentá de nuevo.',
      }))
      return
    }

    const clienteNombrePorId = Object.fromEntries(
      clientesResult.data.map((c) => [c.id, c.nombre]),
    )
    const planNombrePorId = Object.fromEntries(planesResult.data.map((p) => [p.id, p.nombre]))

    setSelectsState({
      clientes: clientesResult.data,
      planes: planesResult.data,
      clienteNombrePorId,
      planNombrePorId,
      selectsLoading: false,
      selectsError: null,
    })
  }, [])

  const cargar = useCallback(async (page: number, clienteId: string | null) => {
    pageRef.current = page
    clienteFiltroRef.current = clienteId
    setPagosState((prev) => ({
      ...prev,
      loading: true,
      error: null,
      page,
      clienteFiltro: clienteId,
    }))

    const result = await listarPagos(page, clienteId ?? undefined)

    if (result.kind === 'ok') {
      setPagosState({
        pagos: result.data,
        total: result.total,
        page,
        clienteFiltro: clienteId,
        loading: false,
        error: null,
      })
      return
    }

    setPagosState((prev) => ({ ...prev, loading: false, error: mensajeDeError(result.kind) }))
  }, [])

  // Recarga con el `clienteFiltro` actual (spec Block 1, "Logic").
  const cargarPagina = useCallback(
    (page: number) => cargar(page, clienteFiltroRef.current),
    [cargar],
  )

  // Fija el filtro y recarga desde page=1 (spec Block 1, "Logic").
  const cambiarFiltro = useCallback((clienteId: string | null) => cargar(1, clienteId), [cargar])

  const registrar = useCallback(
    async (datos: {
      cliente_id: string
      plan_id: number
      monto: number
      fecha_pago: string
      metodo_pago: 'efectivo' | 'tarjeta' | 'transferencia'
      fecha_vencimiento: string
    }): Promise<AccionResult> => {
      const result = await registrarPago(datos)

      if (result.kind === 'ok') {
        // Recarga la página actual desde el backend (fuente de verdad) en
        // vez de agregar `datos`/`result.pago` al estado local — AC-12.
        await cargar(pageRef.current, clienteFiltroRef.current)
        return { ok: true }
      }

      if (result.kind === 'validation_error') {
        return { ok: false, message: result.message }
      }

      setPagosState((prev) => ({ ...prev, error: mensajeDeError(result.kind) }))
      return { ok: false, message: mensajeDeError(result.kind) }
    },
    [cargar],
  )

  const eliminar = useCallback(
    async (id: string): Promise<AccionResult> => {
      const result = await eliminarPago(id)

      if (result.kind === 'ok') {
        // Recarga la página actual desde el backend — AC-12.
        await cargar(pageRef.current, clienteFiltroRef.current)
        return { ok: true }
      }

      if (result.kind === 'not_found') {
        // A diferencia de `usePlanes.eliminar`, acá NO se filtra `pagos` de
        // forma síncrona: `FilaPago` reacciona al mismo resultado seteando su
        // propio estado `noEncontrado` para mostrar "Este pago ya no existe".
        // Si ambos setState (este y el de FilaPago) se procesaran en el mismo
        // batch, la fila se desmontaría antes de poder pintar el mensaje —
        // bug encontrado por module-verifier en FEAT-011. El pago sale de la
        // lista únicamente vía el refetch real que dispara `onRefrescar`
        // (FilaPago → PagosView.cargarPagina), una vez que el usuario ya vio
        // el mensaje.
        return { ok: false, message: 'not_found' }
      }

      setPagosState((prev) => ({ ...prev, error: mensajeDeError(result.kind) }))
      return { ok: false, message: mensajeDeError(result.kind) }
    },
    [cargar],
  )

  return {
    ...pagosState,
    ...selectsState,
    cargarSelects,
    cargarPagina,
    cambiarFiltro,
    registrar,
    eliminar,
  }
}
