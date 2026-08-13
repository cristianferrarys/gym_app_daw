import { useState, type FormEvent } from 'react'
import styles from './FormularioAltaCliente.module.css'

interface DatosCliente {
  nombre: string
  email: string
  telefono: string
}

interface FormularioAltaClienteProps {
  onSubmit: (datos: DatosCliente) => Promise<{ ok: boolean; message?: string }>
}

const EMAIL_REGEX = /^[^\s@]+@[^\s@]+\.[^\s@]+$/

export interface ErroresValidacion {
  nombre?: string
  email?: string
  telefono?: string
}

// Función pura de validación de cliente (FR-07, spec Block 2), exportada
// para que `FilaCliente` (Block 3) la reutilice en el modo edición en vez de
// reimplementar el mismo regex/reglas.
export function validarDatosCliente(datos: DatosCliente): ErroresValidacion {
  const errores: ErroresValidacion = {}

  if (datos.nombre.trim() === '') {
    errores.nombre = 'El nombre es obligatorio'
  }

  if (datos.telefono.trim() === '') {
    errores.telefono = 'El teléfono es obligatorio'
  }

  if (!EMAIL_REGEX.test(datos.email)) {
    errores.email = 'El email tiene un formato inválido'
  }

  return errores
}

const CAMPOS_VACIOS: DatosCliente = { nombre: '', email: '', telefono: '' }

// Consumidor puro de una prop `onSubmit` inyectada (spec Block 2, "Logic") —
// no importa `useClientes` directamente, para poder testearse con un mock
// trivial sin acoplarse al hook.
export function FormularioAltaCliente({ onSubmit }: FormularioAltaClienteProps) {
  const [datos, setDatos] = useState<DatosCliente>(CAMPOS_VACIOS)
  const [errores, setErrores] = useState<ErroresValidacion>({})
  const [errorEnvio, setErrorEnvio] = useState<string | null>(null)
  const [exito, setExito] = useState(false)
  const [enviando, setEnviando] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setExito(false)
    setErrorEnvio(null)

    const erroresValidacion = validarDatosCliente(datos)
    setErrores(erroresValidacion)

    if (Object.keys(erroresValidacion).length > 0) {
      return
    }

    setEnviando(true)
    const resultado = await onSubmit(datos)
    setEnviando(false)

    if (resultado.ok) {
      setDatos(CAMPOS_VACIOS)
      setExito(true)
      return
    }

    // NFR-03: el mensaje se muestra tal cual viene del backend, sin
    // adornarlo. Los datos tipeados se mantienen (AC-02) para corregir sin
    // reescribir todo.
    setErrorEnvio(resultado.message ?? 'Ocurrió un error al dar de alta al cliente')
  }

  function handleChange(campo: keyof DatosCliente, valor: string) {
    setDatos((prev) => ({ ...prev, [campo]: valor }))
  }

  return (
    <form onSubmit={handleSubmit} className={styles.form} noValidate>
      {errorEnvio && <p className={styles.errorEnvio}>{errorEnvio}</p>}
      {exito && <p className={styles.exito}>Cliente creado correctamente</p>}

      <div className={styles.field}>
        <label htmlFor="cliente-nombre" className={styles.label}>
          Nombre
        </label>
        <input
          id="cliente-nombre"
          type="text"
          value={datos.nombre}
          onChange={(event) => handleChange('nombre', event.target.value)}
          disabled={enviando}
          className={styles.input}
        />
        {errores.nombre && <p className={styles.errorCampo}>{errores.nombre}</p>}
      </div>

      <div className={styles.field}>
        <label htmlFor="cliente-email" className={styles.label}>
          Email
        </label>
        <input
          id="cliente-email"
          type="text"
          value={datos.email}
          onChange={(event) => handleChange('email', event.target.value)}
          disabled={enviando}
          className={styles.input}
        />
        {errores.email && <p className={styles.errorCampo}>{errores.email}</p>}
      </div>

      <div className={styles.field}>
        <label htmlFor="cliente-telefono" className={styles.label}>
          Teléfono
        </label>
        <input
          id="cliente-telefono"
          type="text"
          value={datos.telefono}
          onChange={(event) => handleChange('telefono', event.target.value)}
          disabled={enviando}
          className={styles.input}
        />
        {errores.telefono && <p className={styles.errorCampo}>{errores.telefono}</p>}
      </div>

      <button type="submit" disabled={enviando} className={styles.button}>
        Dar de alta
      </button>
    </form>
  )
}
