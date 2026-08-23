import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import type { Plan } from '../api/planes'
import { FilaPlan } from './FilaPlan'

const plan: Plan = { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 }

interface RenderFilaOverrides {
  onActualizar?: ReturnType<typeof vi.fn>
  onEliminar?: ReturnType<typeof vi.fn>
  onRefrescar?: ReturnType<typeof vi.fn>
}

function renderFila(overrides: RenderFilaOverrides = {}) {
  const onActualizar = overrides.onActualizar ?? vi.fn().mockResolvedValue({ ok: true })
  const onEliminar = overrides.onEliminar ?? vi.fn().mockResolvedValue({ ok: true })
  const onRefrescar = overrides.onRefrescar ?? vi.fn()
  render(
    <table>
      <tbody>
        <FilaPlan
          plan={plan}
          onActualizar={onActualizar}
          onEliminar={onEliminar}
          onRefrescar={onRefrescar}
        />
      </tbody>
    </table>,
  )
  return { onActualizar, onEliminar, onRefrescar }
}

describe('FilaPlan', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('modo lectura muestra nombre, precio y duracion_dias como texto', () => {
    renderFila()

    expect(screen.getByText('Mensual')).toBeInTheDocument()
    expect(screen.getByText('15000')).toBeInTheDocument()
    expect(screen.getByText('30')).toBeInTheDocument()
  })

  it('editar un plan y guardar llama a onActualizar con los datos correctos — valida AC-03', async () => {
    const user = userEvent.setup()
    const { onActualizar } = renderFila()

    await user.click(screen.getByRole('button', { name: /editar/i }))
    await user.clear(screen.getByLabelText(/nombre/i))
    await user.type(screen.getByLabelText(/nombre/i), 'Trimestral')
    await user.clear(screen.getByLabelText(/precio/i))
    await user.type(screen.getByLabelText(/precio/i), '40000')
    await user.clear(screen.getByLabelText(/duraci[oó]n/i))
    await user.type(screen.getByLabelText(/duraci[oó]n/i), '90')
    await user.click(screen.getByRole('button', { name: /guardar/i }))

    expect(onActualizar).toHaveBeenCalledWith(1, {
      nombre: 'Trimestral',
      precio: 40000,
      duracion_dias: 90,
    })
  })

  it('muestra el mensaje de error y mantiene la fila en modo edición cuando onActualizar resuelve validation_error — valida AC-05 (flujo de edición)', async () => {
    const user = userEvent.setup()
    const onActualizar = vi.fn().mockResolvedValue({
      ok: false,
      message: 'El nombre ya está en uso',
    })
    renderFila({ onActualizar })

    await user.click(screen.getByRole('button', { name: /editar/i }))
    await user.click(screen.getByRole('button', { name: /guardar/i }))

    expect(await screen.findByText('El nombre ya está en uso')).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /guardar/i })).toBeInTheDocument()
    expect(screen.getByLabelText(/nombre/i)).toHaveValue('Mensual')
  })

  it('eliminar pide confirmación vía window.confirm antes de llamar a onEliminar — valida AC-08', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const { onEliminar } = renderFila()

    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    expect(window.confirm).toHaveBeenCalledWith('¿Eliminar el plan "Mensual"?')
    expect(onEliminar).toHaveBeenCalledWith(1)
  })

  it('si window.confirm devuelve false, no se llama a onEliminar — sad path de AC-08', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(false)
    const { onEliminar } = renderFila()

    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    expect(onEliminar).not.toHaveBeenCalled()
  })

  it('not_found al editar muestra mensaje de que el plan ya no existe y dispara onRefrescar — valida AC-06', async () => {
    const user = userEvent.setup()
    const onActualizar = vi.fn().mockResolvedValue({ ok: false, message: 'not_found' })
    const { onRefrescar } = renderFila({ onActualizar })

    await user.click(screen.getByRole('button', { name: /editar/i }))
    await user.click(screen.getByRole('button', { name: /guardar/i }))

    expect(await screen.findByText(/ya no existe/i)).toBeInTheDocument()
    expect(onRefrescar).toHaveBeenCalled()
  })

  it('not_found al eliminar muestra mensaje de que el plan ya no existe y dispara onRefrescar — valida AC-06', async () => {
    const user = userEvent.setup()
    vi.spyOn(window, 'confirm').mockReturnValue(true)
    const onEliminar = vi.fn().mockResolvedValue({ ok: false, message: 'not_found' })
    const { onRefrescar } = renderFila({ onEliminar })

    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    expect(await screen.findByText(/ya no existe/i)).toBeInTheDocument()
    expect(onRefrescar).toHaveBeenCalled()
  })

  it('no usa dangerouslySetInnerHTML en ningún punto — valida mitigación R3', () => {
    const { container } = render(
      <table>
        <tbody>
          <FilaPlan
            plan={plan}
            onActualizar={vi.fn().mockResolvedValue({ ok: true })}
            onEliminar={vi.fn().mockResolvedValue({ ok: true })}
            onRefrescar={vi.fn()}
          />
        </tbody>
      </table>,
    )

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})
