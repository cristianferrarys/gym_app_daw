import type { Cliente } from '../api/clientes'
import { FilaCliente } from './FilaCliente'
import styles from './TablaClientes.module.css'

type AccionResult = { ok: boolean; message?: string }

interface DatosCliente {
  nombre: string
  email: string
  telefono: string
}

interface TablaClientesProps {
  clientes: Cliente[]
  onGuardar: (id: string, datos: DatosCliente) => Promise<AccionResult>
  onCambiarEstado: (id: string, estado: Cliente['estado']) => Promise<AccionResult>
}

// Shell sin estado propio (spec Block 3, "Logic"): mapea `clientes` a una
// `FilaCliente` por elemento. Todo el contenido de cada fila se renderiza
// como texto JSX — prohibido `dangerouslySetInnerHTML` (mismo threat model
// heredado de `historial-pagos`).
export function TablaClientes({ clientes, onGuardar, onCambiarEstado }: TablaClientesProps) {
  return (
    <table className={styles.table}>
      <thead className={styles.thead}>
        <tr>
          <th className={styles.th}>Nombre</th>
          <th className={styles.th}>Email</th>
          <th className={styles.th}>Teléfono</th>
          <th className={styles.th}>Código de acceso</th>
          <th className={styles.th}>Estado</th>
          <th className={styles.th}>Acciones</th>
        </tr>
      </thead>
      <tbody>
        {clientes.map((cliente) => (
          <FilaCliente
            key={cliente.id}
            cliente={cliente}
            onGuardar={onGuardar}
            onCambiarEstado={onCambiarEstado}
          />
        ))}
      </tbody>
    </table>
  )
}
