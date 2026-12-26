// @vitest-environment jsdom
import { expect, it, vi } from 'vitest'
import { setupServer } from 'msw/node'
import { existsSync } from 'node:fs'

it('renders the storefront and buys a seeded product without a backend', async () => {
  vi.stubGlobal('localStorage', { getItem: () => null, setItem: vi.fn() })
  history.replaceState(null, '', '/demo')
  document.body.innerHTML = '<div id="root"></div>'
  const { products } = await import('../src/msw/demo.msw')
  const { handlers } = await import('../src/msw/handlers')
  const server = setupServer(...handlers)
  const unhandled = []
  const start = () =>
    server.listen({
      onUnhandledRequest: (req) => {
        unhandled.push(req.url)
        throw new Error(req.url)
      }
    })
  vi.doMock('../src/msw/browser', () => ({ worker: { use: (...handlers) => server.use(...handlers), start } }))
  try {
    await import('../src/main')
    const link = (path) => document.querySelector(`a[href="/demo${path}"]`)
    const button = (label) => [...document.querySelectorAll('button')].find((el) => el.textContent.trim() === label)
    const wait = (fn) => vi.waitFor(fn, { timeout: 4000 })
    await wait(() => expect(link('/2')).toBeTruthy())
    expect(link('/home')).toBeTruthy()
    expect(document.body.textContent).toContain('minhanh_demo')
    for (const product of products) {
      expect(existsSync('public' + product.images[0].media_meta.image_url)).toBe(true)
      expect(link('/' + product.id).textContent).toContain(product.name)
    }
    link('/2').click()
    await wait(() => expect(button('Mua ngay')).toBeTruthy())
    button('Mua ngay').click()
    await wait(() => expect(button('Mua hàng')).toBeTruthy())
    expect(location.pathname).toBe('/demo/cart')
    await wait(() => expect(document.body.textContent).toContain(products[1].name))
    button('Mua hàng').click()
    await wait(() => expect(document.body.textContent).not.toContain(products[1].name))
    const visit = (path) => {
      history.pushState(null, '', '/demo' + path)
      window.dispatchEvent(new PopStateEvent('popstate'))
    }
    visit('/user/purchase')
    await wait(() => expect(document.body.textContent).toContain(products[1].name))
    visit('/?name=Balo')
    await wait(() => expect(link('/21')).toBeTruthy())
    await wait(() => expect(link('/1')).toBeNull())
    visit('/user/account/profile')
    await wait(() => expect(document.body.textContent).toContain('minhanh@example.com'))
    const avatar = document.querySelector('img[alt="avatar"]')
    avatar.parentElement.parentElement.dispatchEvent(new MouseEvent('mouseenter'))
    await wait(() => expect(button('Đăng xuất')).toBeTruthy())
    button('Đăng xuất').click()
    await wait(() => expect(document.querySelector('input[name="email"]')).toBeTruthy())
    expect(location.pathname).toBe('/demo/login')
    expect(button('Google').disabled).toBe(true)
    for (const [name, value] of Object.entries({ email: 'demo@example.com', password: 'example123' })) {
      const input = document.querySelector(`input[name="${name}"]`)
      Object.getOwnPropertyDescriptor(HTMLInputElement.prototype, 'value').set.call(input, value)
      input.dispatchEvent(new Event('input', { bubbles: true }))
    }
    button('Đăng nhập').click()
    await wait(() => expect(link('/home')).toBeTruthy())
    expect(document.body.textContent).toContain('minhanh_demo')
    visit('/home')
    await wait(() => expect(document.body.textContent).toContain('Gợi ý hôm nay'))
    expect(unhandled).toEqual([])
  } finally {
    server.close()
  }
}, 20000)
