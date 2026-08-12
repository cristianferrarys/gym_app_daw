import '@testing-library/jest-dom/vitest'
import { cleanup } from '@testing-library/react'
import { afterEach } from 'vitest'

// `test.globals` no está habilitado en vite.config.ts (Block 2), así que RTL
// no detecta automáticamente el `afterEach` del test runner para desmontar
// componentes entre tests — se registra a mano para evitar que el DOM se
// acumule entre `render()` de distintos tests.
afterEach(() => {
  cleanup()
})
