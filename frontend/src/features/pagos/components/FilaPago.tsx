import { useState } from 'react'
import type { Pago } from '../api/pagos'
import styles from './FilaPago.module.css'

interface FilaPagoProps {
  pago: Pago
  clienteNombrePorId: Record<string, string>
  planNombrePorId: Record<number, string>
  onEliminar: (id: string) => Promise<{ ok: boolean; message?: string }>
  // Invocado cuando el pago ya no existe en el backend (not_found), para que
  // PagosView recargue la página actual — mismo patrón que FilaPlan/FilaCliente.
  onRefrescar: () => void
}

// Resuelve un id (cliente_id UUID o plan_id numérico) a su nombre vía el mapa
// recibido; si no está presente (fuera de los primeros CLIENTES_PLANES_SIZE,
// riesgo aceptado en el PRD), cae al fallback `#${id.slice(0,8)}` (spec
// Block 1/3, "Logic").
function resolverNombre<T extends string | number>(
  id: T,
  mapa: Record<T, string>,
): string {
  const nombre = mapa[id]
  if (nombre !== undefined) {
    return nombre
  }
  return `#${String(id).slice(0, 8)}`
}

// Fila de solo lectura (spec Block 3, "Logic") — el backend de FEAT-010 no
// expone actualización de pagos, a diferencia de FilaPlan/FilaCliente. Todo
// el contenido se renderiza como texto JSX — prohibido
// `dangerouslySetInnerHTML` (mismo threat model heredado del resto de la
// feature).
export function FilaPago({
  pago,
  clienteNombrePorId,
  planNombrePorId,
  onEliminar,
  onRefrescar,
}: FilaPagoProps) {
  const [errorFila, setErrorFila] = useState<string | null>(null)
  const [procesando, setProcesando] = useState(false)
  const [noEncontrado, setNoEncontrado] = useState(false)

  async function eliminar() {
    // AC-07 / mitigación heredada del threat model: confirmación nativa ANTES
    // de emitir el DELETE. Si el usuario cancela, no se llama a onEliminar.
    const confirmado = window.confirm('¿Eliminar este pago?')
    if (!confirmado) {
      return
    }

    setErrorFila(null)
    setProcesando(true)
    const resultado = await onEliminar(pago.id)
    setProcesando(false)

    if (resultado.ok) {
      return
    }

    if (resultado.message === 'not_found') {
      // Corrección sobre el spec original (AC-09 del PRD, "spec-FEAT-011.md"
      // Block 3 decía tratamiento silencioso — se descarta por contradecir
      // el AC): se muestra el mensaje de que el pago ya no existe, mismo
      // patrón que FilaPlan.eliminar.
      setNoEncontrado(true)
      onRefrescar()
      return
    }

    setErrorFila(resultado.message ?? 'No se pudo completar la operación')
  }

  if (noEncontrado) {
    return (
      <tr className={styles.row}>
        <td className={styles.td} colSpan={7}>
          Este pago ya no existe
        </td>
      </tr>
    )
  }

  const nombreCliente = resolverNombre(pago.cliente_id, clienteNombrePorId)
  const nombrePlan = resolverNombre(pago.plan_id, planNombrePorId)

  return (
    <tr className={styles.row}>
      <td className={styles.td}>{pago.fecha_pago}</td>
      <td className={styles.td}>{pago.monto}</td>
      <td className={styles.td}>{pago.metodo_pago}</td>
      <td className={styles.td}>{pago.fecha_vencimiento}</td>
      <td className={styles.td}>{nombreCliente}</td>
      <td className={styles.td}>{nombrePlan}</td>
      <td className={styles.td}>
        {errorFila && <p className={styles.errorInline}>{errorFila}</p>}
        <button type="button" onClick={eliminar} disabled={procesando} className={styles.button}>
          Eliminar
        </button>
      </td>
    </tr>
  )
}
