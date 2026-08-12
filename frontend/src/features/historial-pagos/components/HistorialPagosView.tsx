import { PAGE_SIZE } from '../api/pagos'
import { useHistorialPagos } from '../hooks/useHistorialPagos'
import { BuscadorSocio } from './BuscadorSocio'
import { Paginacion } from './Paginacion'
import { TablaPagos } from './TablaPagos'

// Orquesta la feature vía `useHistorialPagos` — nunca hace `fetch` directo
// (spec Block 3, "Logic" punto 6).
export function HistorialPagosView() {
  const { status, pagos, total, page, buscar, irAPagina } = useHistorialPagos()

  return (
    <div>
      <BuscadorSocio onBuscar={buscar} loading={status === 'loading'} />

      {status === 'loading' && <p>Cargando...</p>}

      {status === 'not_found' && <p>No se encontró ningún socio con ese código de acceso</p>}

      {status === 'empty' && <p>Este socio todavía no tiene pagos registrados</p>}

      {status === 'error' && <p>Ocurrió un error al buscar el historial. Intentá de nuevo.</p>}

      {status === 'success' && (
        <>
          <TablaPagos pagos={pagos} />
          <Paginacion
            page={page}
            total={total}
            size={PAGE_SIZE}
            onAnterior={() => irAPagina(page - 1)}
            onSiguiente={() => irAPagina(page + 1)}
          />
        </>
      )}
    </div>
  )
}
