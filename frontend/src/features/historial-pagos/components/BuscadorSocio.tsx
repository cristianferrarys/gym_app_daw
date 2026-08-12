import { useState, type FormEvent } from 'react'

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
    <form onSubmit={handleSubmit}>
      <label htmlFor="codigo-acceso">Código de acceso</label>
      <input
        id="codigo-acceso"
        type="text"
        value={codigoAcceso}
        onChange={(event) => setCodigoAcceso(event.target.value)}
        disabled={loading}
      />
      <button type="submit" disabled={loading}>
        Buscar
      </button>
    </form>
  )
}
