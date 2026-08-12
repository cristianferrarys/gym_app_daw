import { describe, expect, it } from 'vitest'
import { isTheme, resolveInitialTheme } from './theme'

describe('resolveInitialTheme', () => {
  it('devuelve el valor guardado cuando es "light"', () => {
    expect(resolveInitialTheme('light', true)).toBe('light')
  })

  it('devuelve el valor guardado cuando es "dark"', () => {
    expect(resolveInitialTheme('dark', false)).toBe('dark')
  })

  it('ignora un valor guardado inválido ("sepia") y usa prefersDark', () => {
    expect(resolveInitialTheme('sepia', true)).toBe('dark')
    expect(resolveInitialTheme('sepia', false)).toBe('light')
  })

  it('ignora un valor guardado vacío ("") y usa prefersDark', () => {
    expect(resolveInitialTheme('', true)).toBe('dark')
  })

  it('ignora un valor guardado null y usa prefersDark', () => {
    expect(resolveInitialTheme(null, true)).toBe('dark')
  })

  it('resolveInitialTheme(null, true) devuelve "dark"', () => {
    expect(resolveInitialTheme(null, true)).toBe('dark')
  })

  it('resolveInitialTheme(null, false) devuelve "light"', () => {
    expect(resolveInitialTheme(null, false)).toBe('light')
  })
})

describe('isTheme', () => {
  it('acepta "light"', () => {
    expect(isTheme('light')).toBe(true)
  })

  it('acepta "dark"', () => {
    expect(isTheme('dark')).toBe(true)
  })

  it('rechaza cualquier otro string', () => {
    expect(isTheme('sepia')).toBe(false)
    expect(isTheme('')).toBe(false)
    expect(isTheme('Light')).toBe(false)
  })

  it('rechaza null', () => {
    expect(isTheme(null)).toBe(false)
  })
})
