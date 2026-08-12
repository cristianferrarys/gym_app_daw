import { PAGE_SIZE } from '../api/pagos'
import { useHistorialPagos } from '../hooks/useHistorialPagos'
import { BuscadorSocio } from './BuscadorSocio'
import { Paginacion } from './Paginacion'
import { TablaPagos } from './TablaPagos'
import styles from './HistorialPagosView.module.css'

// Orquesta la feature vía `useHistorialPagos` — nunca hace `fetch` directo
// (spec Block 3, "Logic" punto 6).
export function HistorialPagosView() {
  const { status, pagos, total, page, buscar, irAPagina } = useHistorialPagos()

  return (
    <div className={styles.page}>
      <BuscadorSocio onBuscar={buscar} loading={status === 'loading'} />

      {status === 'loading' && <p className={styles.statusLoading}>Cargando...</p>}

      {status === 'not_found' && (
        <p className={styles.statusNotice}>No se encontró ningún socio con ese código de acceso</p>
      )}

      {status === 'empty' && (
        <p className={styles.statusNotice}>Este socio todavía no tiene pagos registrados</p>
      )}

      {status === 'error' && (
        <p className={styles.statusError}>
          Ocurrió un error al buscar el historial. Intentá de nuevo.
        </p>
      )}

      {status === 'success' && (
        <div className={styles.results}>
          <TablaPagos pagos={pagos} />
          <Paginacion
            page={page}
            total={total}
            size={PAGE_SIZE}
            onAnterior={() => irAPagina(page - 1)}
            onSiguiente={() => irAPagina(page + 1)}
          />
        </div>
      )}
    </div>
  )
}
