import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { HistorialPagosView } from './HistorialPagosView'

function jsonResponse(body: unknown, status: number): Response {
  return new Response(JSON.stringify(body), {
    status,
    headers: { 'Content-Type': 'application/json' },
  })
}

async function buscar(codigo: string) {
  const user = userEvent.setup()
  render(<HistorialPagosView />)
  await user.type(screen.getByLabelText(/código de acceso/i), codigo)
  await user.click(screen.getByRole('button', { name: /buscar/i }))
  return user
}

describe('HistorialPagosView', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
  })

  it('AC-02: búsqueda con pagos muestra la tabla con los datos correctos', async () => {
    const body = {
      data: [
        {
          id: 'p1',
          monto: 5000,
          fecha_pago: '2026-08-01',
          metodo_pago: 'efectivo',
          fecha_vencimiento: '2026-09-01',
          plan_id: 1,
        },
      ],
      total: 1,
    }
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse(body, 200)))

    await buscar('ABC123')

    await waitFor(() => expect(screen.getByText('Plan #1')).toBeInTheDocument())
    expect(screen.getByRole('table')).toBeInTheDocument()
  })

  it('AC-03: código inexistente (404) muestra el mensaje de no encontrado, sin tabla', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({}, 404)))

    await buscar('NOEXISTE')

    await waitFor(() =>
      expect(
        screen.getByText('No se encontró ningún socio con ese código de acceso'),
      ).toBeInTheDocument(),
    )
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('AC-04: socio sin pagos (200, data vacía) muestra mensaje distinto al de AC-03, sin tabla', async () => {
    vi.stubGlobal('fetch', vi.fn().mockResolvedValue(jsonResponse({ data: [], total: 0 }, 200)))

    await buscar('ABC123')

    await waitFor(() =>
      expect(
        screen.getByText('Este socio todavía no tiene pagos registrados'),
      ).toBeInTheDocument(),
    )
    expect(
      screen.queryByText('No se encontró ningún socio con ese código de acceso'),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('AC-06: mientras la promesa está pendiente, muestra carga y deshabilita el formulario', async () => {
    let resolveFetch: (value: Response) => void = () => {}
    const pending = new Promise<Response>((resolve) => {
      resolveFetch = resolve
    })
    vi.stubGlobal('fetch', vi.fn().mockReturnValue(pending))

    const user = userEvent.setup()
    render(<HistorialPagosView />)
    await user.type(screen.getByLabelText(/código de acceso/i), 'ABC123')
    await user.click(screen.getByRole('button', { name: /buscar/i }))

    expect(screen.getByText(/cargando/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/código de acceso/i)).toBeDisabled()
    expect(screen.getByRole('button', { name: /buscar/i })).toBeDisabled()

    resolveFetch(jsonResponse({ data: [], total: 0 }, 200))
    await waitFor(() =>
      expect(
        screen.getByText('Este socio todavía no tiene pagos registrados'),
      ).toBeInTheDocument(),
    )
  })

  it('error genérico: fetch rechaza la promesa muestra un mensaje distinto de AC-03/AC-04, sin tabla', async () => {
    vi.stubGlobal('fetch', vi.fn().mockRejectedValue(new Error('network down')))

    await buscar('ABC123')

    await waitFor(() => {
      const mensajeError = screen.queryByText(
        /ocurrió un error al buscar el historial/i,
      )
      expect(mensajeError).toBeInTheDocument()
    })
    expect(
      screen.queryByText('No se encontró ningún socio con ese código de acceso'),
    ).not.toBeInTheDocument()
    expect(
      screen.queryByText('Este socio todavía no tiene pagos registrados'),
    ).not.toBeInTheDocument()
    expect(screen.queryByRole('table')).not.toBeInTheDocument()
  })

  it('aplica una clase de CSS Module al contenedor raíz (rediseño FEAT-004)', () => {
    const { container } = render(<HistorialPagosView />)

    expect((container.firstChild as HTMLElement).className).toBeTruthy()
  })
})
