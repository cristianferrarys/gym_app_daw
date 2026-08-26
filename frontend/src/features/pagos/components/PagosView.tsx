import { useEffect } from 'react'
import { PAGE_SIZE } from '../api/pagos'
import { usePagos } from '../hooks/usePagos'
import { FormularioPago } from './FormularioPago'
import { Paginacion } from './Paginacion'
import { TablaPagos } from './TablaPagos'
import styles from './PagosView.module.css'

// Orquestador de la feature (spec Block 3, "Logic"): único componente que
// consume `usePagos()` directamente — FormularioPago/TablaPagos/FilaPago
// reciben todo por props, mismo criterio que PlanesView/ClientesView.
export function PagosView() {
  const {
    pagos,
    total,
    page,
    clienteFiltro,
    error,
    clientes,
    planes,
    clienteNombrePorId,
    planNombrePorId,
    selectsLoading,
    selectsError,
    cargarSelects,
    cargarPagina,
    cambiarFiltro,
    registrar,
    eliminar,
  } = usePagos()

  useEffect(() => {
    // AC-01/AC-03: al montarse, pobla los selects y carga la primera página
    // de pagos sin filtro.
    void cargarSelects()
    void cargarPagina(1)
  }, [cargarSelects, cargarPagina])

  function handleCambiarFiltro(valor: string) {
    cambiarFiltro(valor === '' ? null : valor)
  }

  return (
    <div className={styles.page}>
      {/* selectsError y error (de listar/eliminar pagos) se muestran al tope
          de la vista, sin desmontar el formulario ni la tabla — mismo
          criterio que PlanesView. */}
      {selectsError && <p className={styles.statusError}>{selectsError}</p>}
      {error && <p className={styles.statusError}>{error}</p>}

      <div className={styles.filtro}>
        <label htmlFor="pagos-filtro-cliente" className={styles.filtroLabel}>
          Filtrar por cliente
        </label>
        <select
          id="pagos-filtro-cliente"
          value={clienteFiltro ?? ''}
          onChange={(event) => handleCambiarFiltro(event.target.value)}
          className={styles.filtroSelect}
        >
          <option value="">Todos los clientes</option>
          {clientes.map((cliente) => (
            <option key={cliente.id} value={cliente.id}>
              {cliente.nombre}
            </option>
          ))}
        </select>
      </div>

      <div className={styles.results}>
        <FormularioPago
          clientes={clientes}
          planes={planes}
          deshabilitado={selectsLoading || selectsError !== null}
          onRegistrar={registrar}
        />
        <TablaPagos
          pagos={pagos}
          clienteNombrePorId={clienteNombrePorId}
          planNombrePorId={planNombrePorId}
          onEliminar={eliminar}
          onRefrescar={() => cargarPagina(page)}
        />
        <Paginacion
          page={page}
          total={total}
          size={PAGE_SIZE}
          onAnterior={() => cargarPagina(page - 1)}
          onSiguiente={() => cargarPagina(page + 1)}
        />
        <p className={styles.resultsSummary}>{total} pagos registrados</p>
      </div>
    </div>
  )
}
