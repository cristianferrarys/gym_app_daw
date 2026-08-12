import styles from './Paginacion.module.css'

interface PaginacionProps {
  page: number
  total: number
  size: number
  onAnterior: () => void
  onSiguiente: () => void
}

// Sin estado propio — todo derivado de props (NFR-03 de prd-FEAT-003.md),
// para evitar que "disabled" quede desincronizado del `total`/`page` reales.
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
