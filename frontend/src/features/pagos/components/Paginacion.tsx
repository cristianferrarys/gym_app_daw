import styles from './Paginacion.module.css'

interface PaginacionProps {
  page: number
  total: number
  size: number
  onAnterior: () => void
  onSiguiente: () => void
}

// Copia literal, sin estado propio, de
// clientes/components/Paginacion.tsx (spec Block 3, "Files") — se duplica en
// vez de importarse cruzando features porque el proyecto no tiene carpeta
// shared/, mismo criterio ya documentado en ese archivo.
export function Paginacion({ page, total, size, onAnterior, onSiguiente }: PaginacionProps) {
  const disabledAnterior = page === 1
  const disabledSiguiente = page * size >= total

  return (
    <div className={styles.wrapper}>
      <button
        type="button"
        onClick={onAnterior}
        disabled={disabledAnterior}
        className={styles.button}
      >
        Anterior
      </button>
      <button
        type="button"
        onClick={onSiguiente}
        disabled={disabledSiguiente}
        className={styles.button}
      >
        Siguiente
      </button>
    </div>
  )
}
