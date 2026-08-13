import { useState } from 'react'
import { AppShell } from './features/shell/components/AppShell'
import { HistorialPagosView } from './features/historial-pagos/components/HistorialPagosView'
import { ClientesView } from './features/clientes/components/ClientesView'
import styles from './App.module.css'

type Tab = 'pagos' | 'clientes'

// Sin router (decisión de diseño confirmada en PLAN, spec Block 4): un
// `useState` local basta para dos vistas. La vista inactiva se desmonta (no
// se ocultan ambas con CSS) para que cada una dispare su propia carga
// inicial recién cuando se activa.
function App() {
  const [tab, setTab] = useState<Tab>('pagos')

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
      </nav>
      {tab === 'pagos' ? <HistorialPagosView /> : <ClientesView />}
    </AppShell>
  )
}

export default App
