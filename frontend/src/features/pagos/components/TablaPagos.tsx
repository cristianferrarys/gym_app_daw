import type { Pago } from '../api/pagos'
import { FilaPago } from './FilaPago'
import styles from './TablaPagos.module.css'

interface TablaPagosProps {
  pagos: Pago[]
  clienteNombrePorId: Record<string, string>
  planNombrePorId: Record<number, string>
  onEliminar: (id: string) => Promise<{ ok: boolean; message?: string }>
  onRefrescar: () => void
}

// Shell sin estado propio (spec Block 3, "Logic"): mapea `pagos` a una
// `FilaPago` por elemento. Si `pagos.length === 0`, muestra un mensaje en vez
// de una tabla vacía. Todo el contenido se renderiza como texto JSX —
// prohibido `dangerouslySetInnerHTML` (mismo threat model heredado del resto
// de la feature).
export function TablaPagos({
  pagos,
  clienteNombrePorId,
  planNombrePorId,
  onEliminar,
  onRefrescar,
}: TablaPagosProps) {
  return (
    <table className={styles.table}>
      <thead className={styles.thead}>
        <tr>
          <th className={styles.th}>Fecha de pago</th>
          <th className={styles.th}>Monto</th>
          <th className={styles.th}>Método de pago</th>
          <th className={styles.th}>Fecha de vencimiento</th>
          <th className={styles.th}>Cliente</th>
          <th className={styles.th}>Plan</th>
          <th className={styles.th}>Acciones</th>
        </tr>
      </thead>
      <tbody>
        {pagos.length === 0 ? (
          <tr className={styles.emptyRow}>
            <td className={styles.emptyCell} colSpan={7}>
              No hay pagos registrados
            </td>
          </tr>
        ) : (
          pagos.map((pago) => (
            <FilaPago
              key={pago.id}
              pago={pago}
              clienteNombrePorId={clienteNombrePorId}
              planNombrePorId={planNombrePorId}
              onEliminar={onEliminar}
              onRefrescar={onRefrescar}
            />
          ))
        )}
      </tbody>
    </table>
  )
}
