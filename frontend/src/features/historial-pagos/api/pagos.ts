// Cliente HTTP del historial de pagos de un socio (FR-02..FR-05, prd-FEAT-003.md).
// Es el UNICO módulo de la feature que llama a `fetch` — cualquier otro
// consumo pasa por `hooks/useHistorialPagos.ts` (ver spec Block 3, "Logic").

export interface Pago {
  id: string
  monto: number
  fecha_pago: string
  metodo_pago: string
  fecha_vencimiento: string
  plan_id: number
}

export type HistorialPagosResult =
  | { kind: 'ok'; data: Pago[]; total: number }
  | { kind: 'not_found' }
  | { kind: 'error' }

// Tamaño de página por default del endpoint `GET /api/v1/socios/{codigo_acceso}/pagos`
// (el frontend nunca envía `size` — FR-04/Out of Scope de prd-FEAT-003.md).
export const PAGE_SIZE = 20

export async function fetchHistorialPagos(
  codigoAcceso: string,
  page: number,
): Promise<HistorialPagosResult> {
  // encodeURIComponent es obligatorio (mitigación R3 del threat model): el código
  // de acceso lo tipea un usuario y va directo a la URL, sin validación de formato.
  const url = `${import.meta.env.VITE_API_BASE_URL}/api/v1/socios/${encodeURIComponent(codigoAcceso)}/pagos?page=${page}`

  try {
    const response = await fetch(url)

    if (response.status === 404) {
      return { kind: 'not_found' }
    }

    if (response.status === 200) {
      const body = (await response.json()) as { data: Pago[]; total: number }
      return { kind: 'ok', data: body.data, total: body.total }
    }

    return { kind: 'error' }
  } catch {
    return { kind: 'error' }
  }
}
