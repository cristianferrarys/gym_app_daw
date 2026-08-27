import { useState, type FormEvent } from 'react'
import type { Cliente } from '../../clientes/api/clientes'
import type { Plan } from '../../planes/api/planes'
import styles from './FormularioPago.module.css'

export interface DatosPago {
  cliente_id: string
  plan_id: number
  monto: number
  fecha_pago: string
  metodo_pago: 'efectivo' | 'tarjeta' | 'transferencia'
  fecha_vencimiento: string
}

interface FormularioPagoProps {
  clientes: Cliente[]
  planes: Plan[]
  // AC-11: true mientras selectsLoading es true o selectsError no es null —
  // deshabilita todos los campos y el botón de envío.
  deshabilitado: boolean
  onRegistrar: (datos: DatosPago) => Promise<{ ok: boolean; message?: string }>
}

// Función pura de validación de pago (FR-01, spec Block 2), igual patrón que
// `validarDatosPlan`: nunca lanza, devuelve un mensaje o null.
export function validarDatosPago(datos: DatosPago): string | null {
  if (datos.cliente_id.trim() === '') {
    return 'Debés seleccionar un cliente'
  }

  if (!Number.isFinite(datos.plan_id) || datos.plan_id <= 0) {
    return 'Debés seleccionar un plan'
  }

  if (!Number.isFinite(datos.monto) || datos.monto <= 0) {
    return 'El monto debe ser un número mayor a 0'
  }

  if (datos.fecha_pago.trim() === '') {
    return 'La fecha de pago es obligatoria'
  }

  if (datos.fecha_vencimiento.trim() === '') {
    return 'La fecha de vencimiento es obligatoria'
  }

  return null
}

const METODOS_PAGO = ['efectivo', 'tarjeta', 'transferencia'] as const

interface CamposFormulario {
  cliente_id: string
  plan_id: string
  monto: string
  fecha_pago: string
  metodo_pago: (typeof METODOS_PAGO)[number]
  fecha_vencimiento: string
}

const CAMPOS_VACIOS: CamposFormulario = {
  cliente_id: '',
  plan_id: '',
  monto: '',
  fecha_pago: '',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '',
}

// Consumidor puro de props (spec Block 2, "Logic") — no importa `usePagos`
// directamente, para poder testearse en aislamiento, mismo criterio que
// `FormularioPlan`.
export function FormularioPago({
  clientes,
  planes,
  deshabilitado,
  onRegistrar,
}: FormularioPagoProps) {
  const [campos, setCampos] = useState<CamposFormulario>(CAMPOS_VACIOS)
  const [errorValidacion, setErrorValidacion] = useState<string | null>(null)
  const [errorEnvio, setErrorEnvio] = useState<string | null>(null)
  const [enviando, setEnviando] = useState(false)

  async function handleSubmit(event: FormEvent<HTMLFormElement>) {
    event.preventDefault()
    setErrorEnvio(null)

    const datos: DatosPago = {
      cliente_id: campos.cliente_id,
      plan_id: Number(campos.plan_id),
      monto: Number(campos.monto),
      fecha_pago: campos.fecha_pago,
      metodo_pago: campos.metodo_pago,
      fecha_vencimiento: campos.fecha_vencimiento,
    }

    const mensajeValidacion = validarDatosPago(datos)
    setErrorValidacion(mensajeValidacion)

    if (mensajeValidacion) {
      return
    }

    setEnviando(true)
    const resultado = await onRegistrar(datos)
    setEnviando(false)

    if (resultado.ok) {
      setCampos(CAMPOS_VACIOS)
      return
    }

    // AC-08 (validation_error) y AC-10 (network_error/unknown_error) comparten
    // el mismo tratamiento: se muestra el mensaje y se conservan los datos
    // ingresados — no se limpia el formulario.
    setErrorEnvio(resultado.message ?? 'No se pudo completar la operación')
  }

  function handleChange(
    campo: 'cliente_id' | 'plan_id' | 'monto' | 'fecha_pago' | 'fecha_vencimiento',
    valor: string,
  ) {
    setCampos((prev) => ({ ...prev, [campo]: valor }))
  }

  function handleChangeMetodo(valor: CamposFormulario['metodo_pago']) {
    setCampos((prev) => ({ ...prev, metodo_pago: valor }))
  }

  const deshabilitadoCampos = deshabilitado || enviando

  return (
    <form onSubmit={handleSubmit} className={styles.form} noValidate>
      {errorValidacion && <p className={styles.errorEnvio}>{errorValidacion}</p>}
      {errorEnvio && <p className={styles.errorEnvio}>{errorEnvio}</p>}

      <div className={styles.field}>
        <label htmlFor="pago-cliente" className={styles.label}>
          Cliente
        </label>
        <select
          id="pago-cliente"
          value={campos.cliente_id}
          onChange={(event) => handleChange('cliente_id', event.target.value)}
          disabled={deshabilitadoCampos}
          className={styles.select}
        >
          <option value="">-- Seleccionar cliente --</option>
          {clientes.map((cliente) => (
            <option key={cliente.id} value={cliente.id}>
              {cliente.nombre}
            </option>
          ))}
        </select>
      </div>

      <div className={styles.field}>
        <label htmlFor="pago-plan" className={styles.label}>
          Plan
        </label>
        <select
          id="pago-plan"
          value={campos.plan_id}
          onChange={(event) => handleChange('plan_id', event.target.value)}
          disabled={deshabilitadoCampos}
          className={styles.select}
        >
          <option value="">-- Seleccionar plan --</option>
          {planes.map((plan) => (
            <option key={plan.id} value={String(plan.id)}>
              {plan.nombre}
            </option>
          ))}
        </select>
      </div>

      <div className={styles.field}>
        <label htmlFor="pago-monto" className={styles.label}>
          Monto
        </label>
        <input
          id="pago-monto"
          type="number"
          value={campos.monto}
          onChange={(event) => handleChange('monto', event.target.value)}
          disabled={deshabilitadoCampos}
          className={styles.input}
        />
      </div>

      <div className={styles.field}>
        <label htmlFor="pago-fecha-pago" className={styles.label}>
          Fecha de pago
        </label>
        <input
          id="pago-fecha-pago"
          type="date"
          value={campos.fecha_pago}
          onChange={(event) => handleChange('fecha_pago', event.target.value)}
          disabled={deshabilitadoCampos}
          className={styles.input}
        />
      </div>

      <div className={styles.field}>
        <label htmlFor="pago-metodo" className={styles.label}>
          Método de pago
        </label>
        <select
          id="pago-metodo"
          value={campos.metodo_pago}
          onChange={(event) =>
            handleChangeMetodo(event.target.value as CamposFormulario['metodo_pago'])
          }
          disabled={deshabilitadoCampos}
          className={styles.select}
        >
          {METODOS_PAGO.map((metodo) => (
            <option key={metodo} value={metodo}>
              {metodo}
            </option>
          ))}
        </select>
      </div>

      <div className={styles.field}>
        <label htmlFor="pago-fecha-vencimiento" className={styles.label}>
          Fecha de vencimiento
        </label>
        <input
          id="pago-fecha-vencimiento"
          type="date"
          value={campos.fecha_vencimiento}
          onChange={(event) => handleChange('fecha_vencimiento', event.target.value)}
          disabled={deshabilitadoCampos}
          className={styles.input}
        />
      </div>

      <button type="submit" disabled={deshabilitadoCampos} className={styles.button}>
        Registrar pago
      </button>
    </form>
  )
}
