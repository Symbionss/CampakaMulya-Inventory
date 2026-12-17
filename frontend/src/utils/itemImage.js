/**
 * Foto barang.
 * Jika admin sudah mengunggah foto (image_url), foto itu yang dipakai.
 * Jika belum, dipakai foto contoh bawaan berdasarkan kata kunci nama barang,
 * sehingga katalog tidak tampil kosong — tanpa perlu mengubah database.
 */
const FALLBACK_PHOTOS = [
  { keywords: ['tenda'], src: '/images/items/tenda.jpg', credit: 'bsabarnowl · CC BY 2.0' },
  { keywords: ['kursi'], src: '/images/items/kursi.jpg', credit: 'Tony Webster · CC BY 2.0' },
  { keywords: ['meja'], src: '/images/items/meja.jpg' },
  { keywords: ['sound', 'speaker', 'mic', 'pengeras'], src: '/images/items/sound-system.jpg', credit: 'sebilden · CC BY 2.0' },
  { keywords: ['proyektor', 'projector', 'lcd'], src: '/images/items/proyektor.jpg' },
  { keywords: ['genset', 'generator'], src: '/images/items/genset.jpg', credit: 'QuietHut · CC BY 2.0' },
  { keywords: ['terpal'], src: '/images/items/terpal.jpg', credit: 'eggrole · CC BY 2.0' },
  { keywords: ['p3k', 'tandu', 'medis', 'kesehatan'], src: '/images/items/p3k.jpg' },
]

function findFallback(item) {
  const name = `${item.name || ''} ${item.category || ''}`.toLowerCase()
  return FALLBACK_PHOTOS.find((p) => p.keywords.some((k) => name.includes(k)))
}

export function itemImage(item) {
  if (!item) return ''
  if (item.image_url) return item.image_url
  return findFallback(item)?.src || ''
}

/**
 * Nama fotografer untuk foto contoh berlisensi CC BY (wajib dicantumkan).
 * Kosong jika barang sudah punya foto sendiri atau fotonya domain publik/CC0.
 */
export function itemImageCredit(item) {
  if (!item || item.image_url) return ''
  return findFallback(item)?.credit || ''
}
