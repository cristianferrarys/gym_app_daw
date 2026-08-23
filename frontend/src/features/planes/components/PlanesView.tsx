import { useEffect } from 'react'
import { usePlanes } from '../hooks/usePlanes'
import { FormularioPlan } from './FormularioPlan'
import { TablaPlanes } from './TablaPlanes'
import styles from './PlanesView.module.css'

// Orquestador de la feature (spec Block 3, "Logic"): único componente que
// consume `usePlanes()` directamente — FormularioPlan/FilaPlan/TablaPlanes
// reciben todo por props, para poder testearse en aislamiento sin acoplarse
// a la capa de hooks (mismo criterio que ClientesView.tsx).
export function PlanesView() {
  const { planes, total, loading, error, crear, actualizar, eliminar, recargar } = usePlanes()

  useEffect(() => {
    // AC-02: carga el listado completo al montarse la vista.
    void recargar()
  }, [recargar])

  return (
    <div className={styles.page}>
      {loading && <p className={styles.statusLoading}>Cargando...</p>}

      {/* AC-07: un error de red/desconocido muestra un mensaje genérico sin
          desmontar el formulario ni la tabla — la vista queda consistente. */}
      {error && <p className={styles.statusError}>{error}</p>}

      <div className={styles.results}>
        <FormularioPlan onCrear={crear} />
        <TablaPlanes
          planes={planes}
          onActualizar={actualizar}
          onEliminar={eliminar}
          onRefrescar={recargar}
        />
        <p className={styles.resultsSummary}>{total} planes registrados</p>
      </div>
    </div>
  )
}
