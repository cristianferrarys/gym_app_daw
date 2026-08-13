import { useState, type ChangeEvent } from 'react'
import type { Cliente } from '../api/clientes'
import { validarDatosCliente, type ErroresValidacion } from './FormularioAltaCliente'
import styles from './FilaCliente.module.css'

interface DatosCliente {
  nombre: string
  email: string
  telefono: string
}

type AccionResult = { ok: boolean; message?: string }

interface FilaClienteProps {
  cliente: Cliente
  onGuardar: (id: string, datos: DatosCliente) => Promise<AccionResult>
  onCambiarEstado: (id: string, estado: Cliente['estado']) => Promise<AccionResult>
}

const ESTADOS: Cliente['estado'][] = ['activo', 'inactivo', 'moroso']

function datosDesdeCliente(cliente: Cliente): DatosCliente {
  return { nombre: cliente.nombre, email: cliente.email, telefono: cliente.telefono }
}

// Única fila con estado propio de la feature (spec Block 3, "Logic") — el
// modo `editando` es puramente de presentación, no de datos de negocio. El
// <select> de estado en modo lectura SIEMPRE refleja `cliente.estado` (prop),
// nunca un estado local optimista (mitigación R4 del threat model): así un
// error de red no deja la UI mostrando algo que el backend no confirmó.
// Prohibido `dangerouslySetInnerHTML` (mitigación R3) — todo el contenido se
// renderiza como texto JSX.
export function FilaCliente({ cliente, onGuardar, onCambiarEstado }: FilaClienteProps) {
  const [editando, setEditando] = useState(false)
  const [datos, setDatos] = useState<DatosCliente>(() => datosDesdeCliente(cliente))
  const [errores, setErrores] = useState<ErroresValidacion>({})
  const [errorGuardar, setErrorGuardar] = useState<string | null>(null)
  const [guardando, setGuardando] = useState(false)
  const [errorEstado, setErrorEstado] = useState<string | null>(null)

  function iniciarEdicion() {
    setDatos(datosDesdeCliente(cliente))
    setErrores({})
    setErrorGuardar(null)
    setEditando(true)
  }

  function cancelar() {
    setDatos(datosDesdeCliente(cliente))
    setErrores({})
    setErrorGuardar(null)
    setEditando(false)
  }

  async function guardar() {
    const erroresValidacion = validarDatosCliente(datos)
    setErrores(erroresValidacion)

    if (Object.keys(erroresValidacion).length > 0) {
      return
    }

    setGuardando(true)
    const resultado = await onGuardar(cliente.id, datos)
    setGuardando(false)

    if (resultado.ok) {
      setErrorGuardar(null)
      setEditando(false)
      return
    }

    // AC-02/AC-10 aplicado a edición: mensaje inline, sigue en modo edición.
    // El caso `not_found` no llega a mostrarse: el hook ya quitó esta fila de
    // `clientes` (spec Block 3, "Error handling"), así que este componente
    // deja de existir en el próximo render.
    setErrorGuardar(resultado.message ?? 'Ocurrió un error al guardar los cambios')
  }

  async function handleCambiarEstado(event: ChangeEvent<HTMLSelectElement>) {
    setErrorEstado(null)
    const nuevoEstado = event.target.value as Cliente['estado']
    const resultado = await onCambiarEstado(cliente.id, nuevoEstado)

    if (!resultado.ok) {
      setErrorEstado(resultado.message ?? 'No se pudo cambiar el estado')
    }
  }

  function handleChange(campo: keyof DatosCliente, valor: string) {
    setDatos((prev) => ({ ...prev, [campo]: valor }))
  }

  if (editando) {
    return (
      <tr className={styles.row}>
        <td className={styles.td}>
          <label htmlFor={`nombre-${cliente.id}`} className={styles.srOnly}>
            Nombre
          </label>
          <input
            id={`nombre-${cliente.id}`}
            type="text"
            value={datos.nombre}
            onChange={(event) => handleChange('nombre', event.target.value)}
            disabled={guardando}
            className={styles.input}
          />
          {errores.nombre && <p className={styles.errorCampo}>{errores.nombre}</p>}
        </td>
        <td className={styles.td}>
          <label htmlFor={`email-${cliente.id}`} className={styles.srOnly}>
            Email
          </label>
          <input
            id={`email-${cliente.id}`}
            type="text"
            value={datos.email}
            onChange={(event) => handleChange('email', event.target.value)}
            disabled={guardando}
            className={styles.input}
          />
          {errores.email && <p className={styles.errorCampo}>{errores.email}</p>}
        </td>
        <td className={styles.td}>
          <label htmlFor={`telefono-${cliente.id}`} className={styles.srOnly}>
            Teléfono
          </label>
          <input
            id={`telefono-${cliente.id}`}
            type="text"
            value={datos.telefono}
            onChange={(event) => handleChange('telefono', event.target.value)}
            disabled={guardando}
            className={styles.input}
          />
          {errores.telefono && <p className={styles.errorCampo}>{errores.telefono}</p>}
        </td>
        <td className={styles.td}>{cliente.codigo_acceso}</td>
        <td className={styles.td}>{cliente.estado}</td>
        <td className={styles.td}>
          {errorGuardar && <p className={styles.errorInline}>{errorGuardar}</p>}
          <div className={styles.acciones}>
            <button type="button" onClick={guardar} disabled={guardando} className={styles.button}>
              Guardar
            </button>
            <button
              type="button"
              onClick={cancelar}
              disabled={guardando}
              className={styles.buttonSecondary}
            >
              Cancelar
            </button>
          </div>
        </td>
      </tr>
    )
  }

  return (
    <tr className={styles.row}>
      <td className={styles.td}>{cliente.nombre}</td>
      <td className={styles.td}>{cliente.email}</td>
      <td className={styles.td}>{cliente.telefono}</td>
      <td className={styles.td}>{cliente.codigo_acceso}</td>
      <td className={styles.td}>
        <label htmlFor={`estado-${cliente.id}`} className={styles.srOnly}>
          Estado
        </label>
        <select
          id={`estado-${cliente.id}`}
          value={cliente.estado}
          onChange={handleCambiarEstado}
          className={styles.select}
        >
          {ESTADOS.map((estado) => (
            <option key={estado} value={estado}>
              {estado}
            </option>
          ))}
        </select>
        {errorEstado && <p className={styles.errorInline}>{errorEstado}</p>}
      </td>
      <td className={styles.td}>
        <button type="button" onClick={iniciarEdicion} className={styles.button}>
          Editar
        </button>
      </td>
    </tr>
  )
}
