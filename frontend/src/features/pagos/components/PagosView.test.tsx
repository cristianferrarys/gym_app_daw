import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as clientesApi from '../../clientes/api/clientes'
import type { Cliente } from '../../clientes/api/clientes'
import * as planesApi from '../../planes/api/planes'
import type { Plan } from '../../planes/api/planes'
import * as pagosApi from '../api/pagos'
import type { Pago } from '../api/pagos'
import { PagosView } from './PagosView'

const cliente: Cliente = {
  id: 'c1',
  nombre: 'Juan Pérez',
  email: 'juan@mail.com',
  telefono: '1122334455',
  codigo_acceso: 'ABC123',
  estado: 'activo',
}

const plan: Plan = { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 }

const pago: Pago = {
  id: 'p1',
  cliente_id: 'c1',
  plan_id: 1,
  monto: 15000,
  fecha_pago: '2026-08-26',
  metodo_pago: 'efectivo',
  fecha_vencimiento: '2026-09-26',
}

function mockSelectsOk() {
  vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({
    kind: 'ok',
    data: [cliente],
    total: 1,
  })
  vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
}

describe('PagosView', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('al montarse llama a cargarSelects (listarClientes/listarPlanes) y cargarPagina(1) (listarPagos) — valida AC-01/AC-03', async () => {
    mockSelectsOk()
    const listarPagosSpy = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })

    render(<PagosView />)

    await waitFor(() => expect(clientesApi.listarClientes).toHaveBeenCalled())
    await waitFor(() => expect(planesApi.listarPlanes).toHaveBeenCalled())
    await waitFor(() => expect(listarPagosSpy).toHaveBeenCalledWith(1, undefined))
    expect(await screen.findByRole('cell', { name: 'Juan Pérez' })).toBeInTheDocument()
  })

  it('seleccionar un cliente en el filtro llama a cambiarFiltro (listarPagos con ese cliente_id) — valida AC-04', async () => {
    mockSelectsOk()
    const listarPagosSpy = vi
      .spyOn(pagosApi, 'listarPagos')
      .mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })

    const user = userEvent.setup()
    render(<PagosView />)

    await screen.findByRole('cell', { name: 'Juan Pérez' })
    listarPagosSpy.mockClear()

    await user.selectOptions(screen.getByLabelText(/filtrar por cliente/i), 'c1')

    await waitFor(() => expect(listarPagosSpy).toHaveBeenLastCalledWith(1, 'c1'))
  })

  it('Paginacion deshabilita "Anterior" en la página 1 y "Siguiente" cuando page*size >= total — valida AC-05', async () => {
    mockSelectsOk()
    vi.spyOn(pagosApi, 'listarPagos').mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })

    render(<PagosView />)

    await screen.findByRole('cell', { name: 'Juan Pérez' })

    expect(screen.getByRole('button', { name: /anterior/i })).toBeDisabled()
    expect(screen.getByRole('button', { name: /siguiente/i })).toBeDisabled()
  })

  it('tras eliminar con éxito, el pago desaparece de la tabla sin recarga manual — valida AC-12', async () => {
    mockSelectsOk()
    vi.spyOn(pagosApi, 'listarPagos')
      .mockResolvedValueOnce({ kind: 'ok', data: [pago], total: 1 })
      .mockResolvedValue({ kind: 'ok', data: [], total: 0 })
    vi.spyOn(pagosApi, 'eliminarPago').mockResolvedValue({ kind: 'ok' })
    vi.spyOn(window, 'confirm').mockReturnValue(true)

    const user = userEvent.setup()
    render(<PagosView />)

    await screen.findByRole('cell', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    await waitFor(() =>
      expect(screen.queryByRole('cell', { name: 'Juan Pérez' })).not.toBeInTheDocument(),
    )
  })

  it('si eliminar resuelve not_found, la fila muestra "Este pago ya no existe" antes de que el refetch la quite de la tabla — regresión FEAT-011', async () => {
    mockSelectsOk()
    // El refetch disparado por `onRefrescar` (segunda llamada a listarPagos)
    // se controla manualmente con una promesa diferida, para simular que el
    // round-trip real de red tarda más que un microtask — así el test no
    // depende de coincidencias de timing de promesas ya resueltas y valida el
    // invariante real: el mensaje debe pintarse ANTES de que el refetch quite
    // la fila, sin importar cuánto tarde ese refetch.
    let resolverSegundoFetch!: (valor: {
      kind: 'ok'
      data: Pago[]
      total: number
    }) => void
    const segundoFetch = new Promise<{ kind: 'ok'; data: Pago[]; total: number }>((resolve) => {
      resolverSegundoFetch = resolve
    })
    vi.spyOn(pagosApi, 'listarPagos')
      .mockResolvedValueOnce({ kind: 'ok', data: [pago], total: 1 })
      .mockImplementationOnce(() => segundoFetch)
    vi.spyOn(pagosApi, 'eliminarPago').mockResolvedValue({ kind: 'not_found' })
    vi.spyOn(window, 'confirm').mockReturnValue(true)

    const user = userEvent.setup()
    render(<PagosView />)

    await screen.findByRole('cell', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    // El mensaje debe llegar a pintarse en el DOM ANTES de que el refetch
    // (todavía pendiente) resuelva. Si `usePagos` filtra el pago del array en
    // el mismo setState en que `FilaPago` decide mostrar este texto, la fila
    // se desmonta antes de que React la pinte y esta aserción falla.
    expect(await screen.findByText(/este pago ya no existe/i)).toBeInTheDocument()

    // Al resolver el refetch real, el pago sale de la lista (única vía real
    // de que desaparezca, ya con el mensaje visto por el usuario).
    resolverSegundoFetch({ kind: 'ok', data: [], total: 0 })
    await waitFor(() =>
      expect(screen.queryByText(/este pago ya no existe/i)).not.toBeInTheDocument(),
    )
  })

  it('si eliminar falla con network_error, muestra el mensaje de error al tope de la vista y el pago sigue presente — valida AC-10', async () => {
    mockSelectsOk()
    vi.spyOn(pagosApi, 'listarPagos').mockResolvedValue({ kind: 'ok', data: [pago], total: 1 })
    vi.spyOn(pagosApi, 'eliminarPago').mockResolvedValue({ kind: 'network_error' })
    vi.spyOn(window, 'confirm').mockReturnValue(true)

    const user = userEvent.setup()
    render(<PagosView />)

    await screen.findByRole('cell', { name: 'Juan Pérez' })
    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    // El mensaje aparece al tope de la vista (usePagos setea `error` global
    // en network_error, igual que usePlanes.eliminar); FilaPago también lo
    // muestra inline por su propio flujo (mismo patrón que FilaPlan), de ahí
    // `getAllByText` en vez de asumir una única instancia.
    await waitFor(() =>
      expect(screen.getAllByText(/no se pudo conectar con el servidor/i).length).toBeGreaterThanOrEqual(
        1,
      ),
    )
    expect(screen.getByRole('cell', { name: 'Juan Pérez' })).toBeInTheDocument()
  })
})
