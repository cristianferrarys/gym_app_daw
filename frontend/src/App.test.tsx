import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as clientesApi from './features/clientes/api/clientes'
import App from './App'

// `ClientesView` dispara `cargar(1)` al montarse (spec Block 3), así que
// cualquier test que la monte necesita mockear `listarClientes` — igual que
// hace `ClientesView.test.tsx` — para no golpear la red real ni depender de
// un backend levantado.
describe('App', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('monta con el tab "Historial de pagos" activo por default y HistorialPagosView visible, ClientesView no', () => {
    const listarSpy = vi.spyOn(clientesApi, 'listarClientes')

    render(<App />)

    const tabPagos = screen.getByRole('button', { name: /historial de pagos/i })
    const tabClientes = screen.getByRole('button', { name: /^clientes$/i })
    expect(tabPagos).toHaveAttribute('aria-pressed', 'true')
    expect(tabClientes).toHaveAttribute('aria-pressed', 'false')

    expect(screen.getByLabelText(/código de acceso/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /dar de alta/i })).not.toBeInTheDocument()
    expect(listarSpy).not.toHaveBeenCalled()
  })

  it('click en el tab "Clientes" desmonta HistorialPagosView y monta ClientesView', async () => {
    const listarSpy = vi
      .spyOn(clientesApi, 'listarClientes')
      .mockResolvedValue({ kind: 'ok', data: [], total: 0 })

    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: /^clientes$/i }))

    expect(screen.queryByLabelText(/código de acceso/i)).not.toBeInTheDocument()
    await waitFor(() =>
      expect(screen.getByRole('button', { name: /dar de alta/i })).toBeInTheDocument(),
    )
    expect(listarSpy).toHaveBeenCalledWith(1)
  })

  it('volver a clickear el tab "Historial de pagos" restaura esa vista', async () => {
    vi.spyOn(clientesApi, 'listarClientes').mockResolvedValue({ kind: 'ok', data: [], total: 0 })

    const user = userEvent.setup()
    render(<App />)

    await user.click(screen.getByRole('button', { name: /^clientes$/i }))
    await waitFor(() =>
      expect(screen.getByRole('button', { name: /dar de alta/i })).toBeInTheDocument(),
    )

    await user.click(screen.getByRole('button', { name: /historial de pagos/i }))

    expect(screen.getByLabelText(/código de acceso/i)).toBeInTheDocument()
    expect(screen.queryByRole('button', { name: /dar de alta/i })).not.toBeInTheDocument()
  })
})
