import type { ReactNode } from 'react'
import { ThemeToggle } from './ThemeToggle'
import styles from './AppShell.module.css'

interface AppShellProps {
  children: ReactNode
}

// Solo toma `children` a propósito: es la primera barra superior compartida
// de la app (spec Block 3) y no debe acoplarse a ninguna vista concreta —
// las features del roadmap (FEAT-006 en adelante) la envuelven sin cambios.
export function AppShell({ children }: AppShellProps) {
  return (
    <div className={styles.shell}>
      <header className={styles.header}>
        <span className={styles.brand}>GymApp</span>
        <ThemeToggle />
      </header>
      <main className={styles.main}>{children}</main>
    </div>
  )
}
