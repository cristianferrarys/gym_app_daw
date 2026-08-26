// Cliente HTTP del CRUD de clientes (FR-01..FR-06, prd-FEAT-007.md), consumiendo
// el backend ya expuesto por FEAT-006. Es el UNICO módulo de la feature que
// llama a `fetch` — cualquier otro consumo pasa por `hooks/useClientes.ts`
// (ver spec Block 1, "Logic"), mismo principio que
// `historial-pagos/api/pagos.ts`.

export interface Cliente {
  id: string
  nombre: string
  email: string
  telefono: string
  codigo_acceso: string
  estado: 'activo' | 'inactivo' | 'moroso'
}

// Tamaño de página que el frontend siempre envía explícito (spec Block 1,
// "API contract") — el clamping del backend (maxSize=100) es una red de
// seguridad, no algo de lo que este cliente dependa.
export const PAGE_SIZE = 20

interface ErrorEnvelope {
  error: { code: string; message: string }
}

function baseUrl(): string {
  return `${import.meta.env.VITE_API_BASE_URL}/api/v1/clientes`
}

export type CrearClienteResult =
  | { kind: 'ok'; data: Cliente }
  | { kind: 'validation_error'; message: string }
  | { kind: 'email_duplicado'; message: string }
  | { kind: 'error' }

export async function crearCliente(datos: {
  nombre: string
  email: string
  telefono: string
}): Promise<CrearClienteResult> {
  try {
    const response = await fetch(baseUrl(), {
      method: 'POST',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(datos),
    })

    if (response.status === 201) {
      const body = (await response.json()) as { data: Cliente }
      return { kind: 'ok', data: body.data }
    }

    if (response.status === 400) {
      const body = (await response.json()) as ErrorEnvelope
      return { kind: 'validation_error', message: body.error.message }
    }

    if (response.status === 409) {
      const body = (await response.json()) as ErrorEnvelope
      return { kind: 'email_duplicado', message: body.error.message }
    }

    return { kind: 'error' }
  } catch {
    return { kind: 'error' }
  }
}

export type ListarClientesResult =
  | { kind: 'ok'; data: Cliente[]; total: number }
  | { kind: 'error' }

export async function listarClientes(
  page: number,
  size: number = PAGE_SIZE,
): Promise<ListarClientesResult> {
  const url = `${baseUrl()}?page=${page}&size=${size}`

  try {
    const response = await fetch(url)

    if (response.status === 200) {
      const body = (await response.json()) as { data: Cliente[]; total: number }
      return { kind: 'ok', data: body.data, total: body.total }
    }

    return { kind: 'error' }
  } catch {
    return { kind: 'error' }
  }
}

export type ActualizarClienteResult =
  | { kind: 'ok'; data: Cliente }
  | { kind: 'validation_error'; message: string }
  | { kind: 'not_found' }
  | { kind: 'email_duplicado'; message: string }
  | { kind: 'error' }

export async function actualizarCliente(
  id: string,
  datos: { nombre: string; email: string; telefono: string },
): Promise<ActualizarClienteResult> {
  // encodeURIComponent es obligatorio (mitigación R2 del threat model): el id
  // viaja en la URL, defensa en profundidad aunque su origen (la propia API)
  // sea de menor riesgo que un campo tipeado por el usuario.
  const url = `${baseUrl()}/${encodeURIComponent(id)}`

  try {
    const response = await fetch(url, {
      method: 'PUT',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify(datos),
    })

    if (response.status === 200) {
      const body = (await response.json()) as { data: Cliente }
      return { kind: 'ok', data: body.data }
    }

    if (response.status === 400) {
      const body = (await response.json()) as ErrorEnvelope
      return { kind: 'validation_error', message: body.error.message }
    }

    if (response.status === 404) {
      return { kind: 'not_found' }
    }

    if (response.status === 409) {
      const body = (await response.json()) as ErrorEnvelope
      return { kind: 'email_duplicado', message: body.error.message }
    }

    return { kind: 'error' }
  } catch {
    return { kind: 'error' }
  }
}

export type CambiarEstadoResult =
  | { kind: 'ok'; data: Cliente }
  | { kind: 'not_found' }
  | { kind: 'error' }

export async function cambiarEstadoCliente(
  id: string,
  estado: Cliente['estado'],
): Promise<CambiarEstadoResult> {
  // Misma mitigación R2 que actualizarCliente: encodeURIComponent en el id.
  const url = `${baseUrl()}/${encodeURIComponent(id)}/estado`

  try {
    const response = await fetch(url, {
      method: 'PATCH',
      headers: { 'Content-Type': 'application/json' },
      body: JSON.stringify({ estado }),
    })

    if (response.status === 200) {
      const body = (await response.json()) as { data: Cliente }
      return { kind: 'ok', data: body.data }
    }

    if (response.status === 404) {
      return { kind: 'not_found' }
    }

    return { kind: 'error' }
  } catch {
    return { kind: 'error' }
  }
}
