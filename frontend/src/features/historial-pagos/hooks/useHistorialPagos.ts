import { useCallback, useRef, useState } from 'react'
import { fetchHistorialPagos, type Pago } from '../api/pagos'

export type HistorialPagosStatus =
  | 'idle'
  | 'loading'
  | 'not_found'
  | 'empty'
  | 'error'
  | 'success'

interface HistorialPagosState {
  status: HistorialPagosStatus
  pagos: Pago[]
  total: number
  page: number
}

// Único consumidor de `fetchHistorialPagos` de toda la feature — ningún
// componente hace `fetch` directo (spec Block 3, "Logic" punto 2). Otros
// módulos sí importan valores no relacionados con fetch de `api/pagos.ts`
// (ej. `PAGE_SIZE`, una constante compartida, no una llamada de red).
export function useHistorialPagos() {
  const [state, setState] = useState<HistorialPagosState>({
    status: 'idle',
    pagos: [],
    total: 0,
    page: 1,
  })
  // `codigoAcceso` de la última búsqueda; se guarda en un ref (no en el
  // estado renderizado) porque `irAPagina` lo necesita de forma síncrona sin
  // provocar un render extra.
  const codigoAccesoRef = useRef<string | null>(null)

  const ejecutarBusqueda = useCallback(async (codigoAcceso: string, page: number) => {
    setState((prev) => ({ ...prev, status: 'loading' }))
    const result = await fetchHistorialPagos(codigoAcceso, page)

    if (result.kind === 'not_found') {
      setState({ status: 'not_found', pagos: [], total: 0, page })
      return
    }
    if (result.kind === 'error') {
      setState({ status: 'error', pagos: [], total: 0, page })
      return
    }
    setState({
      status: result.data.length === 0 ? 'empty' : 'success',
      pagos: result.data,
      total: result.total,
      page,
    })
  }, [])

  const buscar = useCallback(
    async (codigoAcceso: string) => {
      codigoAccesoRef.current = codigoAcceso
      await ejecutarBusqueda(codigoAcceso, 1)
    },
    [ejecutarBusqueda],
  )

  const irAPagina = useCallback(
    async (page: number) => {
      const codigoAcceso = codigoAccesoRef.current
      if (codigoAcceso === null) {
        return
      }
      await ejecutarBusqueda(codigoAcceso, page)
    },
    [ejecutarBusqueda],
  )

  return { ...state, buscar, irAPagina }
}
