import type { Pago } from '../api/pagos'

interface TablaPagosProps {
  pagos: Pago[]
}

// Todo el contenido se renderiza como texto JSX — PROHIBIDO
// `dangerouslySetInnerHTML` en este componente (mitigación R4 del threat
// model de FEAT-003).
export function TablaPagos({ pagos }: TablaPagosProps) {
  return (
    <table>
      <thead>
        <tr>
          <th>Monto</th>
          <th>Fecha de pago</th>
          <th>Método de pago</th>
          <th>Fecha de vencimiento</th>
          <th>Plan</th>
        </tr>
      </thead>
      <tbody>
        {pagos.map((pago) => (
          <tr key={pago.id}>
            <td>{pago.monto}</td>
            <td>{pago.fecha_pago}</td>
            <td>{pago.metodo_pago}</td>
            <td>{pago.fecha_vencimiento}</td>
            <td>{`Plan #${pago.plan_id}`}</td>
          </tr>
        ))}
      </tbody>
    </table>
  )
}
