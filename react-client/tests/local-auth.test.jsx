// @vitest-environment jsdom
import { expect, it, vi } from 'vitest'

it('renders local sign-in without an external authentication frame', async () => {
  vi.stubGlobal('localStorage', { getItem: () => null, setItem: vi.fn() })
  history.replaceState(null, '', '/login')
  document.body.innerHTML = '<div id="root"></div>'
  vi.doMock('../src/msw/browser', () => ({ worker: { start: vi.fn() } }))
  await import('../src/main')
  await vi.waitFor(() => expect(document.querySelector('input[name="email"]')).toBeTruthy(), { timeout: 5000 })
  expect(document.querySelector('iframe')).toBeNull()
}, 10000)
