import { describe, expect, it } from 'vitest'
import { loginRedirect, registrationLink, registrationRedirect } from '@/utils/authRedirect'

describe('authentication destination', () => {
  it.each(['https://example.com', '//example.com', '/\\example.com', '/\n/path', ['/keys'], undefined])(
    'falls back safely on a malformed login destination %s', (value) => {
      expect(loginRedirect(value)).toBe('/dashboard')
    }
  )

  it.each(['/keys', '/usage?period=30', '/creative-studio?redirect_uri=https://example.com&state=123'])(
    'preserves internal login destinations %s', (value) => {
      expect(loginRedirect(value)).toBe(value)
    }
  )

  it.each(['/login', '/register'] as const)('keeps the key page on the way to %s', (path) => {
    expect(registrationLink(path, '/keys')).toEqual({ path, query: { redirect: '/keys' } })
  })

  it.each([null, undefined, ['/keys'], '/keys?create=1', '/keys/other', '//example.com/keys', 'https://example.com/keys', '/admin'])(
    'drops an unrelated or ambiguous registration destination %s', (value) => {
      expect(registrationRedirect(value)).toBeUndefined()
      expect(registrationLink('/register', value)).toBe('/register')
    }
  )
})
