import { useState, type FormEvent } from 'react'
import styles from './BuscadorSocio.module.css'

interface BuscadorSocioProps {
  onBuscar: (codigoAcceso: string) => void
  loading: boolean
}

export function BuscadorSocio({ onBuscar, loading }: BuscadorSocioProps) {
  const [codigoAcceso, setCodigoAcceso] = useState('')

  function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    onBuscar(codigoAcceso)
  }

  return (
    <form onSubmit={handleSubmit} className={styles.form}>
      <div className={styles.field}>
        <label htmlFor="codigo-acceso" className={styles.label}>
          Código de acceso
        </label>
        <input
          id="codigo-acceso"
          type="text"
          value={codigoAcceso}
          onChange={(event) => setCodigoAcceso(event.target.value)}
          disabled={loading}
          className={styles.input}
        />
      </div>
      <button type="submit" disabled={loading} className={styles.button}>
        Buscar
      </button>
    </form>
  )
}
