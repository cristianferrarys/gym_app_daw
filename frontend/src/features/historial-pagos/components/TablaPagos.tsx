import type { Pago } from '../api/pagos'
import styles from './TablaPagos.module.css'

interface TablaPagosProps {
  pagos: Pago[]
}

// Todo el contenido se renderiza como texto JSX — PROHIBIDO
// `dangerouslySetInnerHTML` en este componente (mitigación R4 del threat
// model de FEAT-003, reafirmada por R1 de threat-FEAT-004.md).
export function TablaPagos({ pagos }: TablaPagosProps) {
  return (
    <table className={styles.table}>
      <thead className={styles.thead}>
        <tr>
          <th className={styles.th}>Monto</th>
          <th className={styles.th}>Fecha de pago</th>
          <th className={styles.th}>Método de pago</th>
          <th className={styles.th}>Fecha de vencimiento</th>
          <th className={styles.th}>Plan</th>
        </tr>
      </thead>
      <tbody>
        {pagos.map((pago) => (
          <tr key={pago.id} className={styles.row}>
            <td className={styles.td}>{pago.monto}</td>
            <td className={styles.td}>{pago.fecha_pago}</td>
            <td className={styles.td}>{pago.metodo_pago}</td>
            <td className={styles.td}>{pago.fecha_vencimiento}</td>
            <td className={styles.td}>{`Plan #${pago.plan_id}`}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
