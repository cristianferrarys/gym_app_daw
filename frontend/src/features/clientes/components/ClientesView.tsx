import { useEffect } from 'react'
import { PAGE_SIZE } from '../api/clientes'
import { useClientes } from '../hooks/useClientes'
import { FormularioAltaCliente } from './FormularioAltaCliente'
import { Paginacion } from './Paginacion'
import { TablaClientes } from './TablaClientes'
import styles from './ClientesView.module.css'

// Orquestador de la feature (equivalente a HistorialPagosView, spec Block 3,
// "Logic"): consume `useClientes()` y nunca hace `fetch` directo — solo
// importa `PAGE_SIZE` (una constante, no una función de red) de
// `api/clientes.ts`.
export function ClientesView() {
  const { status, clientes, total, page, cargar, irAPagina, crear, editar, cambiarEstado } =
    useClientes()

  useEffect(() => {
    void cargar(1)
  }, [cargar])

  return (
    <div className={styles.page}>
      {status === 'loading' && <p className={styles.statusLoading}>Cargando...</p>}

      {status === 'error' && (
        <div className={styles.statusError}>
          <p>Ocurrió un error al cargar el listado de clientes.</p>
          <button type="button" onClick={() => void cargar(page)} className={styles.retryButton}>
            Reintentar
          </button>
        </div>
      )}

      {status === 'empty' && (
        <div className={styles.results}>
          <FormularioAltaCliente onSubmit={crear} />
          <p className={styles.statusNotice}>No hay clientes registrados</p>
        </div>
      )}

      {status === 'success' && (
        <div className={styles.results}>
          <FormularioAltaCliente onSubmit={crear} />
          <TablaClientes clientes={clientes} onGuardar={editar} onCambiarEstado={cambiarEstado} />
          <p className={styles.resultsSummary}>{total} clientes registrados</p>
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
