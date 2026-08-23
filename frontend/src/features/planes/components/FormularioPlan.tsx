import { useState, type FormEvent } from 'react'
import styles from './FormularioPlan.module.css'

interface DatosPlan {
  nombre: string
  precio: number
  duracion_dias: number
}

interface FormularioPlanProps {
  onCrear: (datos: DatosPlan) => Promise<{ ok: boolean; message?: string }>
}

// Función pura de validación de plan (FR-01, spec Block 2), exportada para
// que `FilaPlan` (Block 3) la reutilice en el modo de edición inline sin
// duplicar las reglas.
export function validarDatosPlan(datos: DatosPlan): string | null {
  if (datos.nombre.trim() === '') {
    return 'El nombre es obligatorio'
  }

  if (!Number.isFinite(datos.precio) || datos.precio <= 0) {
    return 'El precio debe ser un número mayor a 0'
  }

  if (!Number.isInteger(datos.duracion_dias) || datos.duracion_dias <= 0) {
    return 'La duración en días debe ser un número entero mayor a 0'
  }

  return null
}

interface CamposFormulario {
  nombre: string
  precio: string
  duracion_dias: string
}

const CAMPOS_VACIOS: CamposFormulario = { nombre: '', precio: '', duracion_dias: '' }

// Consumidor puro de una prop `onCrear` inyectada (spec Block 2, "Logic") —
// no importa `usePlanes` directamente, para poder testearse en aislamiento.
export function FormularioPlan({ onCrear }: FormularioPlanProps) {
  const [campos, setCampos] = useState<CamposFormulario>(CAMPOS_VACIOS)
  const [errorValidacion, setErrorValidacion] = useState<string | null>(null)
  const [errorEnvio, setErrorEnvio] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setErrorEnvio(null)

    const datos: DatosPlan = {
      nombre: campos.nombre,
      precio: Number(campos.precio),
      duracion_dias: Number(campos.duracion_dias),
    }

    const mensajeValidacion = validarDatosPlan(datos)
    setErrorValidacion(mensajeValidacion)

    if (mensajeValidacion) {
      return
    }

    setEnviando(true)
    const resultado = await onCrear(datos)
    setEnviando(false)

    if (resultado.ok) {
      setCampos(CAMPOS_VACIOS)
      return
    }

    // AC-05 (validation_error) y AC-07 (network_error/unknown_error) comparten
    // el mismo tratamiento: se muestra el mensaje y se conservan los datos
    // ingresados — no se limpia el formulario. `usePlanes` ya deriva un
    // mensaje apto para UI en los tres casos (ver `mensajeDeError`).
    setErrorEnvio(resultado.message ?? 'No se pudo completar la operación')
  }

  function handleChange(campo: keyof CamposFormulario, valor: string) {
    setCampos((prev) => ({ ...prev, [campo]: valor }))
  }

  return (
    <form onSubmit={handleSubmit} className={styles.form} noValidate>
      {errorValidacion && <p className={styles.errorEnvio}>{errorValidacion}</p>}
      {errorEnvio && <p className={styles.errorEnvio}>{errorEnvio}</p>}

      <div className={styles.field}>
        <label htmlFor="plan-nombre" className={styles.label}>
          Nombre
        </label>
        <input
          id="plan-nombre"
          type="text"
          value={campos.nombre}
          onChange={(event) => handleChange('nombre', event.target.value)}
          disabled={enviando}
          className={styles.input}
        />
      </div>

      <div className={styles.field}>
        <label htmlFor="plan-precio" className={styles.label}>
          Precio
        </label>
        <input
          id="plan-precio"
          type="number"
          value={campos.precio}
          onChange={(event) => handleChange('precio', event.target.value)}
          disabled={enviando}
          className={styles.input}
        />
      </div>

      <div className={styles.field}>
        <label htmlFor="plan-duracion" className={styles.label}>
          Duración (días)
        </label>
        <input
          id="plan-duracion"
          type="number"
          value={campos.duracion_dias}
          onChange={(event) => handleChange('duracion_dias', event.target.value)}
          disabled={enviando}
          className={styles.input}
        />
      </div>

      <button type="submit" disabled={enviando} className={styles.button}>
        Crear plan
      </button>
    </form>
  )
}
