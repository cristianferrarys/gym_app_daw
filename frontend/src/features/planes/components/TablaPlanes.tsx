import type { Plan } from '../api/planes'
import { FilaPlan } from './FilaPlan'
import styles from './TablaPlanes.module.css'

interface DatosPlan {
  nombre: string
  precio: number
  duracion_dias: number
}

interface TablaPlanesProps {
  planes: Plan[]
  onActualizar: (id: number, datos: DatosPlan) => Promise<{ ok: boolean; message?: string }>
  onEliminar: (id: number) => Promise<{ ok: boolean; message?: string }>
  onRefrescar: () => void
}

// Shell sin estado propio (spec Block 3, "Logic"): mapea `planes` a una
// `FilaPlan` por elemento. Sin paginación, a diferencia de TablaClientes.tsx
// — el backend de FEAT-008 devuelve el listado completo en una sola llamada
// (FR-02). Todo el contenido se renderiza como texto JSX — prohibido
// `dangerouslySetInnerHTML` (mitigación R3).
export function TablaPlanes({ planes, onActualizar, onEliminar, onRefrescar }: TablaPlanesProps) {
  return (
    <table className={styles.table}>
      <thead className={styles.thead}>
        <tr>
          <th className={styles.th}>Nombre</th>
          <th className={styles.th}>Precio</th>
          <th className={styles.th}>Duración (días)</th>
          <th className={styles.th}>Acciones</th>
        </tr>
      </thead>
      <tbody>
        {planes.map((plan) => (
          <FilaPlan
            key={plan.id}
            plan={plan}
            onActualizar={onActualizar}
            onEliminar={onEliminar}
            onRefrescar={onRefrescar}
          />
        ))}
      </tbody>
    </table>
  )
}
