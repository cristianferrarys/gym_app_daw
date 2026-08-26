// Cliente HTTP de pagos administrados (FR-01..FR-07, prd-FEAT-011.md),
// consumiendo el backend ya expuesto por FEAT-010. Es el UNICO módulo de la
// feature que llama a `fetch` — cualquier otro consumo pasa por
// `hooks/usePagos.ts` (ver spec Block 1, "Logic"), mismo principio que
// `clientes/api/clientes.ts` y `planes/api/planes.ts`.

export interface Pago {
  id: string
  cliente_id: string
  plan_id: number
  monto: number
  fecha_pago: string
  metodo_pago: string
  fecha_vencimiento: string
}

export const PAGE_SIZE = 20
// Tope real del backend (services/pagos.go: maxSize) — usado también para
// pedir "todos" los clientes/planes al poblar los selects (NFR-06 del PRD).
// Mitigación #3 del threat model: valor fijo, nunca expuesto como input de
// usuario — no convertirlo en un query param libre sin revisar el clamping
// del backend.
export const CLIENTES_PLANES_SIZE = 100

interface ErrorEnvelope {
  error: { code: string; message: string }
}

function baseUrl(): string {
  return `${import.meta.env.VITE_API_BASE_URL}/api/v1/pagos`
}

// URL de un pago individual — el id (UUID) se serializa siempre con
// `encodeURIComponent` (mitigación NFR-04), mismo patrón que
// `planUrl`/`actualizarCliente`.
function pagoUrl(id: string): string {
  return `${baseUrl()}/${encodeURIComponent(id)}`
}

export type ListarPagosResult =
  | { kind: 'ok'; data: Pago[]; total: number }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function listarPagos(page: number, clienteId?: string): Promise<ListarPagosResult> {
  let url = `${baseUrl()}?page=${page}&size=${PAGE_SIZE}`
  if (clienteId !== undefined) {
    url += `&cliente_id=${encodeURIComponent(clienteId)}`
  }

  let response: Response
  try {
    response = await fetch(url)
  } catch {
    return { kind: 'network_error' }
  }

  try {
    if (response.status === 200) {
      const body = (await response.json()) as { data: Pago[]; total: number }
      return { kind: 'ok', data: body.data, total: body.total }
    }
    return { kind: 'unknown_error' }
  } catch {
    return { kind: 'unknown_error' }
  }
}

export type RegistrarPagoResult =
  | { kind: 'ok'; pago: Pago }
  | { kind: 'validation_error'; message: string }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function registrarPago(datos: {
  cliente_id: string
  plan_id: number
  monto: number
  fecha_pago: string
  metodo_pago: 'efectivo' | 'tarjeta' | 'transferencia'
  fecha_vencimiento: string
}): Promise<RegistrarPagoResult> {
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
      const body = (await response.json()) as { data: Pago }
      return { kind: 'ok', pago: body.data }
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

export type EliminarPagoResult =
  | { kind: 'ok' }
  | { kind: 'not_found' }
  | { kind: 'network_error' }
  | { kind: 'unknown_error' }

export async function eliminarPago(id: string): Promise<EliminarPagoResult> {
  let response: Response
  try {
    response = await fetch(pagoUrl(id), { method: 'DELETE' })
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
