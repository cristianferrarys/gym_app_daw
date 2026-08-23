import { useState } from 'react'
import { AppShell } from './features/shell/components/AppShell'
import { HistorialPagosView } from './features/historial-pagos/components/HistorialPagosView'
import { ClientesView } from './features/clientes/components/ClientesView'
import { PlanesView } from './features/planes/components/PlanesView'
import styles from './App.module.css'

type Tab = 'pagos' | 'clientes' | 'planes'

// Sin router (decisión de diseño confirmada en PLAN, spec Block 4): un
// `useState` local basta para las tres vistas. La vista inactiva se
// desmonta (no se ocultan todas con CSS) para que cada una dispare su
// propia carga inicial recién cuando se activa.
function App() {
  const [tab, setTab] = useState<Tab>('pagos')

  let vistaActiva
  if (tab === 'pagos') {
    vistaActiva = <HistorialPagosView />
  } else if (tab === 'clientes') {
    vistaActiva = <ClientesView />
  } else {
    vistaActiva = <PlanesView />
  }

  return (
    <AppShell>
      <nav className={styles.tabs}>
        <button
          type="button"
          className={styles.tab}
          aria-pressed={tab === 'pagos'}
          onClick={() => setTab('pagos')}
        >
          Historial de pagos
        </button>
        <button
          type="button"
          className={styles.tab}
          aria-pressed={tab === 'clientes'}
          onClick={() => setTab('clientes')}
        >
          Clientes
        </button>
        <button
          type="button"
          className={styles.tab}
          aria-pressed={tab === 'planes'}
          onClick={() => setTab('planes')}
        >
          Planes
        </button>
      </nav>
      {vistaActiva}
    </AppShell>
  )
}

export default App
