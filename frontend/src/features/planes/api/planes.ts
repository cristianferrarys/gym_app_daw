// Cliente HTTP del CRUD de planes de membresía (FR-01..FR-06,
// prd-FEAT-009.md), consumiendo el backend ya expuesto por FEAT-008. Es el
// UNICO módulo de la feature que llama a `fetch` — cualquier otro consumo
// pasa por `hooks/usePlanes.ts` (ver spec Block 1, "Logic"), mismo principio
// que `clientes/api/clientes.ts`.

export interface Plan {
  id: number
  nombre: string
  precio: number
  duracion_dias: number
}

interface ErrorEnvelope {
  error: { code: string; message: string }
}

function baseUrl(): string {
  return `${import.meta.env.VITE_API_BASE_URL}/api/v1/planes`
}

// URL de un plan individual — el id numérico se serializa siempre con
// `encodeURIComponent(String(id))` (mitigación R2 del threat model / NFR-04),
// defensa en profundidad aunque el origen del id sea siempre la propia API.
function planUrl(id: number): string {
  return `${baseUrl()}/${encodeURIComponent(String(id))}`
}

export type ListarPlanesResult =
  | { kind: 'ok'; data: Plan[]; total: number }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function listarPlanes(): Promise<ListarPlanesResult> {
  let response: Response
  try {
    response = await fetch(baseUrl())
  } catch {
    return { kind: 'network_error' }
  }

  try {
    if (response.status === 200) {
      const body = (await response.json()) as { data: Plan[]; total: number }
      return { kind: 'ok', data: body.data, total: body.total }
    }
    return { kind: 'unknown_error' }
  } catch {
    return { kind: 'unknown_error' }
  }
}

export type CrearPlanResult =
  | { kind: 'ok'; plan: Plan }
  | { kind: 'validation_error'; message: string }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function crearPlan(datos: {
  nombre: string
  precio: number
  duracion_dias: number
}): Promise<CrearPlanResult> {
  let response: Response
  try {
    response = await fetch(baseUrl(), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(datos),
    })
  } catch {
    return { kind: 'network_error' }
  }

  try {
    if (response.status === 201) {
      const body = (await response.json()) as { data: Plan }
      return { kind: 'ok', plan: body.data }
    }

    if (response.status === 400) {
      const body = (await response.json()) as ErrorEnvelope
      return { kind: 'validation_error', message: body.error.message }
    }

    return { kind: 'unknown_error' }
  } catch {
    return { kind: 'unknown_error' }
  }
}

export type ActualizarPlanResult =
  | { kind: 'ok'; plan: Plan }
  | { kind: 'validation_error'; message: string }
  | { kind: 'not_found' }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function actualizarPlan(
  id: number,
  datos: { nombre: string; precio: number; duracion_dias: number },
): Promise<ActualizarPlanResult> {
  let response: Response
  try {
    response = await fetch(planUrl(id), {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(datos),
    })
  } catch {
    return { kind: 'network_error' }
  }

  try {
    if (response.status === 200) {
      const body = (await response.json()) as { data: Plan }
      return { kind: 'ok', plan: body.data }
    }

    if (response.status === 400) {
      const body = (await response.json()) as ErrorEnvelope
      return { kind: 'validation_error', message: body.error.message }
    }

    if (response.status === 404) {
      return { kind: 'not_found' }
    }

    return { kind: 'unknown_error' }
  } catch {
    return { kind: 'unknown_error' }
  }
}

export type EliminarPlanResult =
  | { kind: 'ok' }
  | { kind: 'not_found' }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function eliminarPlan(id: number): Promise<EliminarPlanResult> {
  let response: Response
  try {
    response = await fetch(planUrl(id), { method: 'DELETE' })
  } catch {
    return { kind: 'network_error' }
  }

  if (response.status === 200) {
    return { kind: 'ok' }
  }

  if (response.status === 404) {
    return { kind: 'not_found' }
  }

  return { kind: 'unknown_error' }
}
