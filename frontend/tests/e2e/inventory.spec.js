import { test, expect } from '@playwright/test'

// Frontend menolak token yang bukan JWT atau sudah kedaluwarsa, jadi mock perlu
// token berbentuk JWT dengan exp jauh di masa depan (tanda tangan tidak dicek di browser).
function base64Url(value) {
  return Buffer.from(JSON.stringify(value)).toString('base64url')
}
const MOCK_JWT = `${base64Url({ alg: 'HS256', typ: 'JWT' })}.${base64Url({ sub: '1', exp: 4102444800 })}.e2e-signature`
const MOCK_ADMIN = { id: 1, username: 'admin', role: 'admin', full_name: 'Administrator Desa' }

function createStatefulMockBackend() {
  const state = {
    items: [
      {
        id: 1,
        name: 'Tenda Acara Desa (4x6m)',
        code: 'INV-CMG-001',
        category: 'Sarana Acara',
        stock: 4,
        min_stock: 1,
        condition: 'Baik',
        location: 'Gudang Balai Desa',
        price: 75000,
        image_url: null,
        service_mode: 'rent',
      },
      {
        id: 2,
        name: 'Proyektor LCD & Layar',
        code: 'INV-CMG-005',
        category: 'Elektronik',
        stock: 2,
        min_stock: 1,
        condition: 'Baik',
        location: 'Ruang Sekdes',
        price: 0,
        image_url: null,
        service_mode: 'borrow',
      },
    ],
    borrowings: [],
    publicReturns: [],
    nextBorrowingId: 1,
    nextReturnId: 1,
  }

  return async function handleRoute(route) {
    const req = route.request()
    const url = new URL(req.url())
    const path = url.pathname
    const method = req.method()

    const json = (status, body) =>
      route.fulfill({
        status,
        contentType: 'application/json',
        body: JSON.stringify(body),
      })

    if (path === '/api/health' && method === 'GET') {
      return json(200, { success: true, message: 'Server berjalan normal.', data: { status: 'ok', database: 'connected' } })
    }

    if (path === '/api/public-config' && method === 'GET') {
      return json(200, {
        success: true,
        message: 'OK',
        data: {
          rental_qris_link: 'https://qris.test/campakamulya',
          rental_qris_image_url: '',
          admin_whatsapp_number: '6281234567890',
        },
      })
    }

    if (path === '/api/items' && method === 'GET') {
      return json(200, {
        success: true,
        message: 'OK',
        data: state.items,
        meta: { page: 1, limit: 200, total: state.items.length },
      })
    }

    if (path === '/api/borrowings' && method === 'GET') {
      const includeHidden = url.searchParams.get('include_hidden') === 'true'
      const isAdmin = Boolean(req.headers()['authorization'])
      const digits = (v) => String(v || '').replace(/\D/g, '').replace(/^62/, '0')
      const phone = digits(url.searchParams.get('phone'))
      if (!isAdmin && phone.length < 9) {
        return json(422, { success: false, message: 'Masukkan nomor HP/WhatsApp yang dipakai saat mengajukan.' })
      }
      const list = (includeHidden && isAdmin
        ? state.borrowings
        : state.borrowings.filter((b) => !b.hidden_from_tracking_at)
      ).filter((b) => isAdmin || digits(b.borrower_phone) === phone)
      return json(200, {
        success: true,
        message: 'OK',
        data: list,
        meta: { page: 1, limit: 100, total: list.length },
      })
    }

    if (path === '/api/borrowings' && method === 'POST') {
      const bodyStr = req.postData() || ''
      const getField = (name) => {
        const match = bodyStr.match(new RegExp(`name="${name}"\\r?\\n\\r?\\n([^\\r\\n]+)`))
        return match ? match[1].trim() : ''
      }
      const itemId = Number(getField('item_id') || 1)
      const quantity = Number(getField('quantity') || 1)
      const days = Number(getField('rental_duration_days') || getField('duration_days') || 1)
      const borrowType = getField('borrow_type') || 'penyewaan'
      const item = state.items.find((i) => i.id === itemId)

      const created = {
        id: state.nextBorrowingId++,
        borrow_type: borrowType,
        item_id: item.id,
        item_name: item.name,
        borrower_name: getField('borrower_name') || 'Budi Santoso',
        borrower_phone: getField('borrower_phone') || '081234567890',
        borrower_address: getField('borrower_address') || '',
        quantity,
        status: 'pending',
        notes: getField('notes') || '',
        submitted_at: new Date().toISOString(),
        requested_borrow_date: getField('requested_borrow_date') || '2026-12-20',
        borrow_date: null,
        expected_return: '2026-12-22',
        duration_days: days,
        rental_duration_days: borrowType === 'penyewaan' ? days : 0,
        rental_total_price: borrowType === 'penyewaan' ? item.price * quantity * days : 0,
        return_request_status: 'none',
        payment_status: borrowType === 'penyewaan' ? 'pending' : 'not_required',
        hidden_from_tracking_at: null,
      }
      state.borrowings.unshift(created)
      return json(201, { success: true, message: 'Pengajuan berhasil dikirim.', data: created })
    }

    const approveMatch = path.match(/^\/api\/borrowings\/(\d+)\/approve$/)
    if (approveMatch && method === 'PATCH') {
      const id = Number(approveMatch[1])
      const b = state.borrowings.find((x) => x.id === id)
      const item = state.items.find((i) => i.id === b.item_id)
      if (item.stock < b.quantity) {
        return json(409, { success: false, message: 'Stok barang tidak mencukupi.', error: { code: 'INSUFFICIENT_STOCK' } })
      }
      item.stock -= b.quantity
      b.status = 'borrowed'
      b.borrow_date = '2026-12-11'
      return json(200, { success: true, message: 'Disetujui.', data: b })
    }

    const reqReturnMatch = path.match(/^\/api\/borrowings\/(\d+)\/request-return$/)
    if (reqReturnMatch && method === 'POST') {
      const id = Number(reqReturnMatch[1])
      const b = state.borrowings.find((x) => x.id === id)
      b.return_request_status = 'pending'
      b.condition_on_return = 'Baik'
      const pr = {
        id: state.nextReturnId++,
        type: 'linked',
        borrowing_id: b.id,
        item_id: b.item_id,
        item_name: b.item_name,
        borrow_type: b.borrow_type,
        returner_name: b.borrower_name,
        returner_phone: b.borrower_phone,
        condition_on_return: 'Baik',
        return_notes: '',
        submitted_at: new Date().toISOString(),
        status: 'pending',
      }
      state.publicReturns.unshift(pr)
      return json(200, { success: true, message: 'Pengajuan pengembalian terkirim.', data: b })
    }

    const verifyReturnMatch = path.match(/^\/api\/borrowings\/(\d+)\/verify-return$/)
    if (verifyReturnMatch && method === 'POST') {
      const id = Number(verifyReturnMatch[1])
      const b = state.borrowings.find((x) => x.id === id)
      const item = state.items.find((i) => i.id === b.item_id)
      item.stock += b.quantity
      b.status = 'returned'
      b.return_request_status = 'verified'
      const linked = state.publicReturns.find((r) => r.borrowing_id === b.id)
      if (linked) linked.status = 'verified'
      return json(200, { success: true, message: 'Pengembalian diverifikasi.', data: b })
    }

    if (path === '/api/auth/login' && method === 'POST') {
      return json(200, {
        success: true,
        message: 'Login berhasil.',
        data: { token: MOCK_JWT, user: MOCK_ADMIN },
      })
    }

    // Panel admin memverifikasi sesi ke server setiap halaman dimuat.
    if (path === '/api/auth/me' && method === 'GET') {
      const auth = req.headers()['authorization'] || ''
      if (auth !== `Bearer ${MOCK_JWT}`) {
        return json(401, { success: false, message: 'Sesi tidak valid.' })
      }
      return json(200, { success: true, message: 'OK', data: MOCK_ADMIN })
    }

    if (path === '/api/returns-public' && method === 'GET') {
      return json(200, { success: true, message: 'OK', data: state.publicReturns, meta: { page: 1, limit: 200, total: state.publicReturns.length } })
    }

    if (path === '/api/dashboard/summary' && method === 'GET') {
      return json(200, {
        success: true,
        message: 'OK',
        data: {
          total_items: state.items.length,
          total_stock_units: state.items.reduce((acc, it) => acc + it.stock, 0),
          low_stock_count: 0,
          pending_borrowings: state.borrowings.filter((b) => b.status === 'pending').length,
          active_borrowings: state.borrowings.filter((b) => b.status === 'borrowed').length,
          pending_returns: state.publicReturns.filter((r) => r.status === 'pending').length,
          verified_rental_total: 150000,
          low_stock_items: [],
          monthly_stats: [],
          category_counts: [],
        },
      })
    }

    return json(404, { success: false, message: 'Mock endpoint not found' })
  }
}

test('alur lengkap pinjam/sewa, approve admin, pengembalian, verifikasi stok & responsivitas layar', async ({ page }) => {
  await page.route('**/api/**', createStatefulMockBackend())

  // 1. Warga membuka portal publik & memastikan tidak ada horizontal overflow
  await page.goto('/')
  await expect(page.getByText('Tenda Acara Desa (4x6m)')).toBeVisible()
  await expect(page.getByText('Tersedia 4 unit')).toBeVisible()

  const publicOverflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
  expect(publicOverflow).toBeFalsy()

  // 2. Warga mengajukan sewa barang lewat formulir bertahap
  await page.getByRole('button', { name: 'Sewa Barang' }).first().click()
  await expect(page.getByText('Formulir Sewa Barang')).toBeVisible()

  // Langkah 1 -> 2
  await page.getByRole('button', { name: 'Lanjut' }).click()
  // Langkah 2: Isi identitas warga
  await page.getByPlaceholder('Contoh: Budi Santoso').fill('Budi Santoso')
  await page.getByPlaceholder('Contoh: 081234567890').fill('081234567890')
  await page.getByRole('button', { name: 'Lanjut' }).click()
  // Langkah 3: QRIS -> Lanjut
  await page.getByRole('button', { name: 'Lanjut' }).click()
  // Langkah 4: Konfirmasi -> Kirim
  await page.getByRole('button', { name: 'Kirim Pengajuan' }).click()

  await expect(page.getByText('Terima Kasih, Budi Santoso!')).toBeVisible()
  await page.getByRole('button', { name: 'Selesai' }).click()

  // Cek muncul di daftar Cek Status
  const statusSection = page.locator('#cek-status')
  await expect(statusSection.locator('span').filter({ hasText: 'Menunggu Persetujuan Admin' })).toBeVisible()

  // 3. Admin login & menyetujui pengajuan
  await page.goto('/login')
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password', { exact: true }).fill('admin123')
  await page.getByRole('button', { name: 'Masuk ke Panel Admin' }).click()
  await expect(page).toHaveURL(/\/admin$/)

  await page.goto('/admin/borrowings')
  await expect(page.getByText('Budi Santoso')).toBeVisible()
  await page.getByRole('button', { name: 'Setujui' }).click()
  await expect(page.locator('span').filter({ hasText: 'Sedang Dipinjam' })).toBeVisible()

  const adminOverflow = await page.evaluate(() => document.documentElement.scrollWidth > window.innerWidth)
  expect(adminOverflow).toBeFalsy()

  // 4. Kembali ke portal warga -> stok berkurang menjadi 3 -> ajukan pengembalian
  await page.goto('/')
  await expect(page.getByText('Tersedia 3 unit')).toBeVisible()
  // Status hanya muncul setelah warga memasukkan nomor HP-nya sendiri
  await expect(statusSection.getByText('Budi Santoso')).toHaveCount(0)
  await statusSection.getByPlaceholder('Contoh: 0812 3456 7890').fill('081234567890')
  await statusSection.getByRole('button', { name: 'Cek Status' }).click()
  await page.getByRole('button', { name: 'Ajukan Pengembalian' }).click()
  await page.getByRole('button', { name: 'Kirim Pengajuan Pengembalian' }).click()
  await expect(statusSection.locator('span').filter({ hasText: 'Menunggu Cek Admin' })).toBeVisible()

  // 5. Admin verifikasi pengembalian -> stok kembali menjadi 4
  await page.goto('/admin/borrowings')
  await page.getByRole('button', { name: 'Verifikasi Kembali' }).click()
  await page.getByRole('button', { name: 'Verifikasi & Kembalikan Stok' }).click()
  await expect(page.locator('span').filter({ hasText: 'Selesai Dikembalikan' })).toBeVisible()

  await page.goto('/')
  await expect(page.getByText('Tersedia 4 unit')).toBeVisible()
})

test('pengembalian lewat menu ditautkan ke peminjaman & status berubah otomatis', async ({ page }) => {
  const item = { id: 5, name: 'Proyektor LCD', code: 'INV-CMG-005', category: 'Elektronik', stock: 1, borrowed_quantity: 1, price: 0, service_mode: 'borrow' }
  const borrowing = {
    id: 4, borrow_type: 'peminjaman', item_id: 5, item_name: item.name, borrower_name: 'Budi Santoso',
    borrower_phone: '0812*****890', quantity: 1, status: 'borrowed', return_request_status: 'none',
  }
  let unlinkedReturns = 0
  await page.clock.install()
  await page.route('**/api/**', (route) => {
    const url = new URL(route.request().url())
    const ok = (data) => route.fulfill({ json: { success: true, data } })
    if (url.pathname === '/api/items') return ok([item])
    if (url.pathname === '/api/public-config') return ok({})
    if (url.pathname === '/api/borrowings') return ok(url.searchParams.get('phone') === '081234567890' ? [borrowing] : [])
    if (url.pathname === '/api/borrowings/4/request-return') {
      borrowing.return_request_status = 'pending'
      return ok(borrowing)
    }
    if (url.pathname === '/api/returns-public') unlinkedReturns += 1
    return ok({})
  })

  await page.goto('/')
  await expect(page.getByText('Tersedia 1 dari 2 unit')).toBeVisible()

  const menu = page.getByRole('button', { name: 'Buka menu' })
  if (await menu.isVisible()) await menu.click()
  await page.getByRole('button', { name: 'Pengembalian', exact: true }).click()
  await page.getByPlaceholder('Contoh: Budi Santoso').fill('Budi Santoso')

  // Nomor HP salah ketik: diberi tahu, tidak terkirim sebagai pengembalian tanpa tautan.
  await page.getByPlaceholder('Contoh: 081234567890').fill('0081234567890')
  await page.getByRole('button', { name: 'Kirim Pengajuan Pengembalian' }).click()
  await expect(page.getByText('Tidak ada peminjaman aktif untuk barang ini')).toBeVisible()
  expect(unlinkedReturns).toBe(0)

  await page.getByPlaceholder('Contoh: 081234567890').fill('081234567890')
  await page.getByRole('button', { name: 'Kirim Pengajuan Pengembalian' }).click()
  const statusSection = page.locator('#cek-status')
  await expect(statusSection.getByText('Menunggu Cek Admin')).toBeVisible()
  await expect(statusSection.getByRole('button', { name: 'Ajukan Pengembalian' })).toHaveCount(0)
  expect(unlinkedReturns).toBe(0)

  // Admin memverifikasi: stok dan status berubah tanpa memuat ulang halaman.
  Object.assign(borrowing, { status: 'returned', return_request_status: 'verified' })
  Object.assign(item, { stock: 2, borrowed_quantity: 0 })
  await page.clock.runFor(16000)
  await expect(page.getByText('Tersedia 2 unit')).toBeVisible()
  await expect(statusSection.locator('span').filter({ hasText: 'Selesai Dikembalikan' })).toBeVisible()
})

test('admin diperingatkan saat pengembalian mandiri cocok dengan peminjaman aktif', async ({ page }) => {
  const borrowing = {
    id: 4, borrow_type: 'peminjaman', item_id: 5, item_name: 'Proyektor LCD', borrower_name: 'Budi Santoso',
    borrower_phone: '081234567890', quantity: 1, status: 'borrowed', return_request_status: 'none',
  }
  const publicReturn = {
    id: 1, type: 'standalone', borrowing_id: null, item_id: 5, item_name: 'Proyektor LCD', returner_name: 'Budi Santoso',
    returner_phone: '+62 812-3456-7890', condition_on_return: 'Baik', status: 'pending',
  }
  await page.route('**/api/**', (route) => {
    const path = new URL(route.request().url()).pathname
    const ok = (data) => route.fulfill({ json: { success: true, data } })
    if (path === '/api/auth/login') return ok({ token: MOCK_JWT, user: MOCK_ADMIN })
    if (path === '/api/auth/me') return ok(MOCK_ADMIN)
    if (path === '/api/borrowings') return ok([borrowing])
    if (path === '/api/returns-public') return ok([publicReturn])
    return ok({})
  })

  await page.goto('/login?redirect=/admin/borrowings')
  await page.getByLabel('Username').fill('admin')
  await page.getByLabel('Password', { exact: true }).fill('admin123')
  await page.getByRole('button', { name: 'Masuk ke Panel Admin' }).click()
  await page.getByRole('button', { name: /Pengembalian Publik/ }).click()
  await expect(page.getByText('Cocok dengan peminjaman aktif #4')).toBeVisible()
})
