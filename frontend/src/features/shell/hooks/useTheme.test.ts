import { act, renderHook } from '@testing-library/react'
import { afterEach, describe, expect, it, vi } from 'vitest'
import { THEME_ATTRIBUTE, THEME_STORAGE_KEY } from '../theme'
import { useTheme } from './useTheme'

function setDomTheme(value: string | null): void {
  if (value === null) {
    document.documentElement.removeAttribute(THEME_ATTRIBUTE)
  } else {
    document.documentElement.setAttribute(THEME_ATTRIBUTE, value)
  }
}

describe('useTheme', () => {
  afterEach(() => {
    vi.unstubAllGlobals()
    vi.restoreAllMocks()
    document.documentElement.removeAttribute(THEME_ATTRIBUTE)
    localStorage.clear()
  })

  it('con data-theme="dark" ya seteado en el DOM, inicializa theme "dark" sin llamar a matchMedia (AC-05)', () => {
    setDomTheme('dark')
    const matchMediaSpy = vi.fn()
    vi.stubGlobal('matchMedia', matchMediaSpy)

    const { result } = renderHook(() => useTheme())

    expect(result.current.theme).toBe('dark')
    expect(matchMediaSpy).not.toHaveBeenCalled()
  })

  it('sin atributo DOM y localStorage vacío, usa el fallback de resolveInitialTheme con matchMedia (AC-01, AC-02)', () => {
    setDomTheme(null)
    vi.stubGlobal('matchMedia', vi.fn().mockReturnValue({ matches: true }))

    const { result } = renderHook(() => useTheme())

    expect(result.current.theme).toBe('dark')
  })

  it('sin atributo DOM, con matchMedia indicando modo claro, inicializa theme "light" (AC-01, AC-02)', () => {
    setDomTheme(null)
    vi.stubGlobal('matchMedia', vi.fn().mockReturnValue({ matches: false }))

    const { result } = renderHook(() => useTheme())

    expect(result.current.theme).toBe('light')
  })

  it('toggleTheme invierte el valor, actualiza el atributo data-theme del DOM y llama a localStorage.setItem con la clave gymapp-theme (AC-03, AC-04)', () => {
    setDomTheme('light')
    const setItemSpy = vi.spyOn(Storage.prototype, 'setItem')

    const { result } = renderHook(() => useTheme())
    expect(result.current.theme).toBe('light')

    act(() => {
      result.current.toggleTheme()
    })

    expect(result.current.theme).toBe('dark')
    expect(document.documentElement.getAttribute(THEME_ATTRIBUTE)).toBe('dark')
    expect(setItemSpy).toHaveBeenCalledWith(THEME_STORAGE_KEY, 'dark')
  })

  it('toggleTheme no lanza ni deja la UI inconsistente cuando localStorage.setItem lanza (AC-06)', () => {
    setDomTheme('light')
    vi.spyOn(Storage.prototype, 'setItem').mockImplementation(() => {
      throw new Error('QuotaExceededError')
    })

    const { result } = renderHook(() => useTheme())

    expect(() => {
      act(() => {
        result.current.toggleTheme()
      })
    }).not.toThrow()

    expect(result.current.theme).toBe('dark')
    expect(document.documentElement.getAttribute(THEME_ATTRIBUTE)).toBe('dark')
  })

  it('no lanza y cae al fallback "light" cuando localStorage.getItem y matchMedia lanzan durante la inicialización', () => {
    setDomTheme(null)
    vi.spyOn(Storage.prototype, 'getItem').mockImplementation(() => {
      throw new Error('SecurityError')
    })
    vi.stubGlobal(
      'matchMedia',
      vi.fn().mockImplementation(() => {
        throw new Error('matchMedia unavailable')
      }),
    )

    let hookResult: ReturnType<typeof renderHook<ReturnType<typeof useTheme>, unknown>> | undefined

    expect(() => {
      hookResult = renderHook(() => useTheme())
    }).not.toThrow()

    expect(hookResult?.result.current.theme).toBe('light')
  })
})
