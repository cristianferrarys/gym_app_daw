import { render, screen } from '@testing-library/react'
import userEvent from '@testing-library/user-event'
import { describe, expect, it, vi } from 'vitest'
import { FormularioAltaCliente } from './FormularioAltaCliente'

async function completarCampos(
  user: ReturnType<typeof userEvent.setup>,
  datos: { nombre: string; email: string; telefono: string },
) {
  await user.type(screen.getByLabelText(/nombre/i), datos.nombre)
  await user.type(screen.getByLabelText(/email/i), datos.email)
  await user.type(screen.getByLabelText(/tel[eé]fono/i), datos.telefono)
}

describe('FormularioAltaCliente', () => {
  it('completar los tres campos válidos y confirmar llama a onSubmit con el payload exacto', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn().mockResolvedValue({ ok: true })
    render(<FormularioAltaCliente onSubmit={onSubmit} />)

    await completarCampos(user, {
      nombre: 'Juan Pérez',
      email: 'juan@mail.com',
      telefono: '1122334455',
    })
    await user.click(screen.getByRole('button', { name: /dar de alta|confirmar|crear/i }))

    expect(onSubmit).toHaveBeenCalledWith({
      nombre: 'Juan Pérez',
      email: 'juan@mail.com',
      telefono: '1122334455',
    })
  })

  it('en éxito limpia los campos y muestra la confirmación sin codigo_acceso en el DOM', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn().mockResolvedValue({ ok: true })
    render(<FormularioAltaCliente onSubmit={onSubmit} />)

    await completarCampos(user, {
      nombre: 'Juan Pérez',
      email: 'juan@mail.com',
      telefono: '1122334455',
    })
    await user.click(screen.getByRole('button', { name: /dar de alta|confirmar|crear/i }))

    expect(await screen.findByText(/cliente creado correctamente/i)).toBeInTheDocument()
    expect(screen.getByLabelText(/nombre/i)).toHaveValue('')
    expect(screen.getByLabelText(/email/i)).toHaveValue('')
    expect(screen.getByLabelText(/tel[eé]fono/i)).toHaveValue('')
    expect(screen.queryByText(/codigo_acceso|código de acceso/i)).not.toBeInTheDocument()
  })

  it('en error muestra el mensaje devuelto y NO limpia los campos', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn().mockResolvedValue({ ok: false, message: 'El email ya está en uso' })
    render(<FormularioAltaCliente onSubmit={onSubmit} />)

    await completarCampos(user, {
      nombre: 'Juan Pérez',
      email: 'juan@mail.com',
      telefono: '1122334455',
    })
    await user.click(screen.getByRole('button', { name: /dar de alta|confirmar|crear/i }))

    expect(await screen.findByText('El email ya está en uso')).toBeInTheDocument()
    expect(screen.getByLabelText(/nombre/i)).toHaveValue('Juan Pérez')
    expect(screen.getByLabelText(/email/i)).toHaveValue('juan@mail.com')
    expect(screen.getByLabelText(/tel[eé]fono/i)).toHaveValue('1122334455')
  })

  it('email con formato inválido bloquea el envío y onSubmit no se llama', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn().mockResolvedValue({ ok: true })
    render(<FormularioAltaCliente onSubmit={onSubmit} />)

    await completarCampos(user, {
      nombre: 'Juan Pérez',
      email: 'no-es-un-email',
      telefono: '1122334455',
    })
    await user.click(screen.getByRole('button', { name: /dar de alta|confirmar|crear/i }))

    expect(onSubmit).not.toHaveBeenCalled()
    expect(await screen.findByText(/email.*(inválido|formato)/i)).toBeInTheDocument()
  })

  it('nombre/telefono vacíos bloquean el envío y onSubmit no se llama', async () => {
    const user = userEvent.setup()
    const onSubmit = vi.fn().mockResolvedValue({ ok: true })
    render(<FormularioAltaCliente onSubmit={onSubmit} />)

    await user.type(screen.getByLabelText(/email/i), 'juan@mail.com')
    await user.click(screen.getByRole('button', { name: /dar de alta|confirmar|crear/i }))

    expect(onSubmit).not.toHaveBeenCalled()
    expect(await screen.findByText(/nombre.*(obligatorio|requerido)/i)).toBeInTheDocument()
    expect(screen.getByText(/tel[eé]fono.*(obligatorio|requerido)/i)).toBeInTheDocument()
  })
})
