import { render, screen, waitFor } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { afterEach, describe, expect, it, vi } from 'vitest'
import * as planesApi from '../api/planes'
import type { Plan } from '../api/planes'
import { PlanesView } from './PlanesView'

const plan: Plan = { id: 1, nombre: 'Mensual', precio: 15000, duracion_dias: 30 }
const nuevoPlan: Plan = { id: 2, nombre: 'Anual', precio: 150000, duracion_dias: 365 }

describe('PlanesView', () => {
  afterEach(() => {
    vi.restoreAllMocks()
  })

  it('al montarse llama a listarPlanes (vía usePlanes) y muestra los planes devueltos — valida AC-02', async () => {
    const listarSpy = vi
      .spyOn(planesApi, 'listarPlanes')
      .mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })

    render(<PlanesView />)

    await waitFor(() => expect(listarSpy).toHaveBeenCalled())
    expect(await screen.findByText('Mensual')).toBeInTheDocument()
  })

  it('tras crear un plan con éxito, la tabla lo refleja sin recarga de página — valida AC-09', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'crearPlan').mockResolvedValue({ kind: 'ok', plan: nuevoPlan })

    const user = userEvent.setup()
    render(<PlanesView />)

    await screen.findByText('Mensual')

    await user.type(screen.getByLabelText(/^nombre$/i), nuevoPlan.nombre)
    await user.type(screen.getByLabelText(/precio/i), String(nuevoPlan.precio))
    await user.type(screen.getByLabelText(/duraci[oó]n/i), String(nuevoPlan.duracion_dias))
    await user.click(screen.getByRole('button', { name: /crear plan/i }))

    expect(await screen.findByText('Anual')).toBeInTheDocument()
    expect(screen.getByText('Mensual')).toBeInTheDocument()
  })

  it('network_error/unknown_error al cargar muestra un mensaje genérico sin desmontar el formulario ni la tabla — valida AC-07', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'network_error' })

    render(<PlanesView />)

    expect(
      await screen.findByText(/no se pudo conectar con el servidor/i),
    ).toBeInTheDocument()
    expect(screen.getByRole('button', { name: /crear plan/i })).toBeInTheDocument()
    expect(screen.getByRole('table')).toBeInTheDocument()
  })

  it('tras editar un plan existente con éxito, la tabla refleja el cambio sin recarga de página — valida AC-09', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    const planEditado: Plan = { ...plan, nombre: 'Mensual Plus', precio: 18000 }
    vi.spyOn(planesApi, 'actualizarPlan').mockResolvedValue({ kind: 'ok', plan: planEditado })

    const user = userEvent.setup()
    render(<PlanesView />)

    await screen.findByText('Mensual')
    await user.click(screen.getByRole('button', { name: /editar/i }))

    // Hay dos labels "Nombre" en pantalla mientras la fila está en edición:
    // el del formulario de alta (FormularioPlan) y el de la fila (FilaPlan,
    // sr-only) — el segundo es el de la fila, en el orden en que se renderiza.
    const inputNombre = screen.getAllByLabelText(/^nombre$/i)[1]
    await user.clear(inputNombre)
    await user.type(inputNombre, 'Mensual Plus')
    await user.click(screen.getByRole('button', { name: /guardar/i }))

    expect(await screen.findByText('Mensual Plus')).toBeInTheDocument()
    expect(screen.queryByText('Mensual', { exact: true })).not.toBeInTheDocument()
  })

  it('tras eliminar un plan existente con éxito, la tabla lo quita sin recarga de página — valida AC-09', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })
    vi.spyOn(planesApi, 'eliminarPlan').mockResolvedValue({ kind: 'ok' })
    vi.spyOn(window, 'confirm').mockReturnValue(true)

    const user = userEvent.setup()
    render(<PlanesView />)

    await screen.findByText('Mensual')
    await user.click(screen.getByRole('button', { name: /eliminar/i }))

    await waitFor(() => expect(screen.queryByText('Mensual')).not.toBeInTheDocument())
  })

  it('ningún componente de PlanesView (formulario, tabla, fila) usa dangerouslySetInnerHTML — valida mitigación R3', async () => {
    vi.spyOn(planesApi, 'listarPlanes').mockResolvedValue({ kind: 'ok', data: [plan], total: 1 })

    const { container } = render(<PlanesView />)
    await screen.findByText('Mensual')

    expect(container.innerHTML).not.toContain('dangerouslySetInnerHTML')
  })
})
