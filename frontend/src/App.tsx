import { useState } from 'react'
import { AppShell } from './features/shell/components/AppShell'
import { HistorialPagosView } from './features/historial-pagos/components/HistorialPagosView'
import { ClientesView } from './features/clientes/components/ClientesView'
import { PlanesView } from './features/planes/components/PlanesView'
import { PagosView } from './features/pagos/components/PagosView'
import styles from './App.module.css'

type Tab = 'historial' | 'pagos-admin' | 'clientes' | 'planes'

// Sin router (decisión de diseño confirmada en PLAN, spec Block 4): un
// `useState` local basta para las cuatro vistas. La vista inactiva se
// desmonta (no se ocultan todas con CSS) para que cada una dispare su
// propia carga inicial recién cuando se activa.
function App() {
  const [tab, setTab] = useState<Tab>('historial')

  let vistaActiva
  if (tab === 'historial') {
    vistaActiva = <HistorialPagosView />
  } else if (tab === 'pagos-admin') {
    vistaActiva = <PagosView />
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
          aria-pressed={tab === 'historial'}
          onClick={() => setTab('historial')}
        >
          Historial de pagos
        </button>
        <button
          type="button"
          className={styles.tab}
          aria-pressed={tab === 'pagos-admin'}
          onClick={() => setTab('pagos-admin')}
        >
          Pagos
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
