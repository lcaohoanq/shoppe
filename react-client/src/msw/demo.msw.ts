import { http, HttpResponse } from 'msw'
import { demoProfile } from 'src/demo'
import { purchasesStatus } from 'src/constants/purchase'
import type { ProductResponse } from 'src/types/product.type'
import type { Purchase, PurchaseStatus } from 'src/types/purchase.type'
import { categoriesRes } from './category.msw'

// Category ID, product name and price in VND.
const catalogSeed: [number, string, number][] = [
  [24, 'Áo polo cotton xanh', 149000],
  [25, 'Áo sát nách nữ', 99000],
  [26, 'Điện thoại 128GB', 5990000],
  [27, 'Ghế ăn cho bé', 359000],
  [28, 'Smart TV 4K', 7490000],
  [29, 'Nồi gang tráng men', 429000],
  [30, 'Laptop văn phòng', 12990000],
  [31, 'Bộ trang điểm', 199000],
  [32, 'Máy ảnh kỹ thuật số', 4590000],
  [33, 'Khẩu trang y tế', 39000],
  [34, 'Đồng hồ dây da', 349000],
  [35, 'Giày cao gót', 299000],
  [36, 'Giày da nam', 399000],
  [37, 'Túi xách nữ màu cam', 279000],
  [38, 'Ấm đun nước siêu tốc', 239000],
  [39, 'Thắt lưng da', 129000],
  [40, 'Bóng đá size 5', 159000],
  [41, 'Sô cô la đen', 65000],
  [42, 'Xe tay ga', 34900000],
  [43, 'Sổ tay bìa cứng', 59000],
  [44, 'Balo vải xanh navy', 189000],
  [45, 'Áo khoác trẻ em', 139000],
  [46, 'Gấu bông nâu mềm', 99000],
  [47, 'Nước giặt', 179000],
  [48, 'Thức ăn thú cưng', 89000],
  [49, 'Voucher mua sắm', 100000],
  [50, 'Bộ dụng cụ sửa chữa', 349000]
]

export const products = catalogSeed.map(([id, productName, price], index) => {
  const category = categoriesRes.data.find((item) => item.id === id)
  if (!category?.img) throw new Error(`Missing demo category ${id}`)
  const { name, img: image } = category
  return {
    id: String(index + 1),
    name: productName,
    description: `${productName} • ${name}`,
    category: { id, name },
    price,
    price_before_discount: Math.round(price * 1.2),
    quantity: 50 + index,
    sold: 100 + ((index * 137) % 1100),
    rating: 4 + ((index * 3) % 11) / 10,
    view: 2500 - index * 37,
    images: [
      {
        id: index + 1,
        product_id: index + 1,
        media_meta: {
          file_name: image.split('/').pop()!,
          image_url: image,
          file_type: 'image/webp',
          file_size: 0,
          created_at: '2025-01-01',
          updated_at: '2025-01-01'
        }
      }
    ]
  } satisfies ProductResponse & { view: number }
})

function catalog(request: Request) {
  const params = new URL(request.url).searchParams
  const search = params.get('name')?.trim().toLowerCase() || ''
  const matches = products.filter(
    (p) =>
      p.name.toLowerCase().includes(search) &&
      (!params.get('category') || String(p.category.id) === params.get('category')) &&
      p.rating >= Number(params.get('rating_filter')) &&
      p.price >= Number(params.get('price_min')) &&
      p.price <= Number(params.get('price_max') || Infinity) &&
      p.id !== params.get('exclude')
  )
  const sort = params.get('sort_by')
  if (sort === 'price' || sort === 'sold' || sort === 'view') {
    matches.sort((a, b) => (a[sort] - b[sort]) * (params.get('order') === 'asc' ? 1 : -1))
  }
  const limit = Math.max(1, Number(params.get('limit')) || 60)
  const pages = Math.max(1, Math.ceil(matches.length / limit))
  const page = Math.min(pages, Math.max(1, Number(params.get('page')) || 1))
  return HttpResponse.json({
    message: 'OK',
    data: matches.slice((page - 1) * limit, page * limit),
    pagination: { total_items: matches.length, total_pages: pages, current_page: page, page_size: limit }
  })
}

export function demoHandlers() {
  let nextId = 1
  function purchase(product: (typeof products)[number], status: PurchaseStatus, count = 1): Purchase {
    const date = '2025-01-01T00:00:00Z'
    return {
      _id: String(nextId++),
      user: 'demo',
      status,
      buy_count: count,
      price: product.price,
      price_before_discount: product.price_before_discount,
      createdAt: date,
      updatedAt: date,
      product: {
        ...product,
        category: { _id: String(product.category.id), name: product.category.name },
        image: product.images[0].media_meta.image_url,
        shop_owner_id: 1,
        createdAt: date,
        updatedAt: date
      }
    }
  }
  const { inCart, delivered, inProgress, waitForConfirmation } = purchasesStatus
  let orders = [purchase(products[0], inCart), purchase(products[2], delivered), purchase(products[5], inProgress)]
  const cartItem = (id: string) => orders.find((p) => p.status === inCart && p.product.id === id)
  const invalid = () => HttpResponse.json({ message: 'Sản phẩm hoặc số lượng không hợp lệ' }, { status: 400 })
  const carts = '/api/demo/carts'
  const signIn = () => HttpResponse.json({ data: { user: demoProfile }, message: 'Đăng nhập mẫu' })
  return [
    http.post('/api/auth/login', signIn),
    http.get('/api/demo/me', () => HttpResponse.json({ data: demoProfile })),
    http.post('/api/demo/auth/register', signIn),
    http.post('/api/demo/qr-login', () => HttpResponse.text('demo-session')),
    http.get('/api/demo/qr-login/:id', () => HttpResponse.json({ status: 'APPROVED', userId: 'demo' })),
    http.get('/api/products', ({ request }) => catalog(request)),
    http.get('/api/products/:id', ({ params }) => {
      const data = products.find((p) => p.id === params.id)
      return data ? HttpResponse.json({ data }) : HttpResponse.json({ message: 'Not found' }, { status: 404 })
    }),
    http.get(carts, ({ request }) => {
      const status = Number(new URL(request.url).searchParams.get('status'))
      return HttpResponse.json({ data: orders.filter((p) => (status ? p.status === status : p.status !== inCart)) })
    }),
    http.post(`${carts}/add-to-cart`, async ({ request }) => {
      const { product_id, quantity } = (await request.json()) as { product_id: string; quantity: number }
      const product = products.find((p) => p.id === product_id)
      const existing = cartItem(product_id)
      const count = (existing?.buy_count || 0) + quantity
      if (!product || !Number.isInteger(quantity) || quantity < 1 || count > product.quantity) return invalid()
      const item = existing || purchase(product, inCart)
      item.buy_count = count
      if (!existing) orders.push(item)
      return HttpResponse.json({ data: item, message: 'Đã thêm vào giỏ hàng' })
    }),
    http.put(`${carts}/update-purchase`, async ({ request }) => {
      const { product_id, buy_count } = (await request.json()) as { product_id: string; buy_count: number }
      const item = cartItem(product_id)
      if (!item || !Number.isInteger(buy_count) || buy_count < 1 || buy_count > item.product.quantity) return invalid()
      item.buy_count = buy_count
      return HttpResponse.json({ data: item })
    }),
    http.delete(carts, async ({ request }) => {
      const ids = (await request.json()) as string[]
      const before = orders.length
      orders = orders.filter((p) => p.status !== inCart || !ids.includes(p._id))
      return HttpResponse.json({ data: { deleted_count: before - orders.length } })
    }),
    http.post(`${carts}/buy-products`, async ({ request }) => {
      const body = (await request.json()) as { product_id: string; buy_count: number }[]
      const items = body.map((row) => cartItem(row.product_id))
      if (!items.length || items.some((item, i) => !item || item.buy_count !== body[i].buy_count)) return invalid()
      items.forEach((item) => {
        item!.status = waitForConfirmation
      })
      return HttpResponse.json({ data: items, message: 'Đã đặt hàng mẫu' })
    }),
    http.patch('/api/demo/auth/change-password', () => HttpResponse.json({ message: 'OK' })),
    http.delete('/api/demo/user/disable-account/:id', () => HttpResponse.json({ message: 'OK' })),
    http.all('/api/demo/*', () => HttpResponse.json({ message: 'Unsupported demo action' }, { status: 404 }))
  ]
}
