/// <reference types="vitest/config" />
import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// https://vite.dev/config/
// server.host se deja sin definir a propósito: el default de Vite es
// `localhost`, nunca `0.0.0.0` (mitigación R2 del threat model de FEAT-003).
export default defineConfig({
  plugins: [react()],
  server: {
    // AC-01 (prd-FEAT-003.md) pide el frontend accesible en localhost:3000.
    // `host` queda sin setear (default `localhost`, ver comentario arriba).
    port: 3000,
  },
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/setupTests.ts'],
    // Block 2 no agrega tests todavía (es scaffolding puro); Block 3 sí los
    // agrega. Sin esto, Vitest sale con código de error al no encontrar
    // ningún archivo *.test.*, lo cual rompería el check de este bloque.
    passWithNoTests: true,
  },
})
