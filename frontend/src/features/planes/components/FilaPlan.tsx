import { useState } from 'react'
import type { Plan } from '../api/planes'
import { validarDatosPlan } from './FormularioPlan'
import styles from './FilaPlan.module.css'

interface DatosPlan {
  nombre: string
  precio: number
  duracion_dias: number
}

interface CamposFormulario {
  nombre: string
  precio: string
  duracion_dias: string
}

interface FilaPlanProps {
  plan: Plan
  onActualizar: (id: number, datos: DatosPlan) => Promise<{ ok: boolean; message?: string }>
  onEliminar: (id: number) => Promise<{ ok: boolean; message?: string }>
  onRefrescar: () => void
}

function camposDesdePlan(plan: Plan): CamposFormulario {
  return {
    nombre: plan.nombre,
    precio: String(plan.precio),
    duracion_dias: String(plan.duracion_dias),
  }
}

// Fila con dos modos (lectura/edición), mismo patrón que FilaCliente (spec
// Block 3, "Logic"). Reutiliza `validarDatosPlan` de FormularioPlan.tsx en
// vez de reimplementar las reglas de validación. Prohibido
// `dangerouslySetInnerHTML` (mitigación R3) — todo el contenido se renderiza
// como texto JSX.
export function FilaPlan({ plan, onActualizar, onEliminar, onRefrescar }: FilaPlanProps) {
  const [editando, setEditando] = useState(false)
  const [campos, setCampos] = useState<CamposFormulario>(() => camposDesdePlan(plan))
  const [errorFila, setErrorFila] = useState<string | null>(null)
  const [procesando, setProcesando] = useState(false)
  const [noEncontrado, setNoEncontrado] = useState(false)

  function iniciarEdicion() {
    setCampos(camposDesdePlan(plan))
    setErrorFila(null)
    setEditando(true)
  }

  function cancelar() {
    setCampos(camposDesdePlan(plan))
    setErrorFila(null)
    setEditando(false)
  }

  function handleChange(campo: keyof CamposFormulario, valor: string) {
    setCampos((prev) => ({ ...prev, [campo]: valor }))
  }

  async function guardar() {
    const datos: DatosPlan = {
      nombre: campos.nombre,
      precio: Number(campos.precio),
      duracion_dias: Number(campos.duracion_dias),
    }

    const mensajeValidacion = validarDatosPlan(datos)
    if (mensajeValidacion) {
      setErrorFila(mensajeValidacion)
      return
    }

    setProcesando(true)
    const resultado = await onActualizar(plan.id, datos)
    setProcesando(false)

    if (resultado.ok) {
      setErrorFila(null)
      setEditando(false)
      return
    }

    if (resultado.message === 'not_found') {
      setNoEncontrado(true)
      onRefrescar()
      return
    }

    // AC-05 aplicado al flujo de edición (spec Block 3, "Logic"): mensaje
    // inline, la fila permanece en modo edición con los datos ingresados —
    // mismo criterio que FormularioPlan en creación.
    setErrorFila(resultado.message ?? 'No se pudo completar la operación')
  }

  async function eliminar() {
    // AC-08 / mitigación R5 del threat model: confirmación nativa ANTES de
    // emitir el DELETE. Si el usuario cancela, no se llama a onEliminar.
    const confirmado = window.confirm(`¿Eliminar el plan "${plan.nombre}"?`)
    if (!confirmado) {
      return
    }

    setErrorFila(null)
    setProcesando(true)
    const resultado = await onEliminar(plan.id)
    setProcesando(false)

    if (resultado.ok) {
      return
    }

    if (resultado.message === 'not_found') {
      setNoEncontrado(true)
      onRefrescar()
      return
    }

    setErrorFila(resultado.message ?? 'No se pudo completar la operación')
  }

  if (noEncontrado) {
    return (
      <tr className={styles.row}>
        <td className={styles.td} colSpan={4}>
          Este plan ya no existe
        </td>
      </tr>
    )
  }

  if (editando) {
    return (
      <tr className={styles.row}>
        <td className={styles.td}>
          <label htmlFor={`nombre-${plan.id}`} className={styles.srOnly}>
            Nombre
          </label>
          <input
            id={`nombre-${plan.id}`}
            type="text"
            value={campos.nombre}
            onChange={(event) => handleChange('nombre', event.target.value)}
            disabled={procesando}
            className={styles.input}
          />
        </td>
        <td className={styles.td}>
          <label htmlFor={`precio-${plan.id}`} className={styles.srOnly}>
            Precio
          </label>
          <input
            id={`precio-${plan.id}`}
            type="number"
            value={campos.precio}
            onChange={(event) => handleChange('precio', event.target.value)}
            disabled={procesando}
            className={styles.input}
          />
        </td>
        <td className={styles.td}>
          <label htmlFor={`duracion-${plan.id}`} className={styles.srOnly}>
            Duración (días)
          </label>
          <input
            id={`duracion-${plan.id}`}
            type="number"
            value={campos.duracion_dias}
            onChange={(event) => handleChange('duracion_dias', event.target.value)}
            disabled={procesando}
            className={styles.input}
          />
        </td>
        <td className={styles.td}>
          {errorFila && <p className={styles.errorInline}>{errorFila}</p>}
          <div className={styles.acciones}>
            <button type="button" onClick={guardar} disabled={procesando} className={styles.button}>
              Guardar
            </button>
            <button
              type="button"
              onClick={cancelar}
              disabled={procesando}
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
      <td className={styles.td}>{plan.nombre}</td>
      <td className={styles.td}>{plan.precio}</td>
      <td className={styles.td}>{plan.duracion_dias}</td>
      <td className={styles.td}>
        {errorFila && <p className={styles.errorInline}>{errorFila}</p>}
        <div className={styles.acciones}>
          <button type="button" onClick={iniciarEdicion} className={styles.button}>
            Editar
          </button>
          <button
            type="button"
            onClick={eliminar}
            disabled={procesando}
            className={styles.buttonSecondary}
          >
            Eliminar
          </button>
        </div>
      </td>
    </tr>
  )
}
