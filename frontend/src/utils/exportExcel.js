/**
 * Membuat dan mengunduh laporan berformat Excel (.xlsx) yang rapi:
 * judul laporan, tanggal cetak, header berwarna, lebar kolom otomatis,
 * format Rupiah, baris belang, dan header yang tetap terlihat saat di-scroll.
 *
 * Pustaka exceljs dimuat secara dinamis agar tidak memperberat halaman lain.
 */
export async function downloadExcel({ fileName, sheetName, title, subtitle, columns, rows }) {
  const { default: ExcelJS } = await import('exceljs')

  const workbook = new ExcelJS.Workbook()
  workbook.creator = 'Inventaris Desa Campaka Mulya'
  workbook.created = new Date()

  const sheet = workbook.addWorksheet(sheetName, {
    views: [{ state: 'frozen', ySplit: 4 }],
    pageSetup: { orientation: 'landscape', fitToPage: true, fitToWidth: 1, fitToHeight: 0, paperSize: 9 },
  })

  const colCount = columns.length
  const lastCol = sheet.getColumn(colCount).letter

  // Baris 1–2: judul & subjudul
  sheet.mergeCells(`A1:${lastCol}1`)
  sheet.getCell('A1').value = title
  sheet.getCell('A1').font = { name: 'Calibri', size: 14, bold: true, color: { argb: 'FF2A3E23' } }
  sheet.getCell('A1').alignment = { horizontal: 'center', vertical: 'middle' }
  sheet.getRow(1).height = 24

  sheet.mergeCells(`A2:${lastCol}2`)
  sheet.getCell('A2').value = subtitle
  sheet.getCell('A2').font = { name: 'Calibri', size: 10, italic: true, color: { argb: 'FF64748B' } }
  sheet.getCell('A2').alignment = { horizontal: 'center' }

  // Baris 4: header tabel
  const headerRow = sheet.getRow(4)
  columns.forEach((col, idx) => {
    const cell = headerRow.getCell(idx + 1)
    cell.value = col.header
    cell.font = { bold: true, color: { argb: 'FFFFFFFF' } }
    cell.fill = { type: 'pattern', pattern: 'solid', fgColor: { argb: 'FF3C5A2E' } }
    cell.alignment = { horizontal: 'center', vertical: 'middle', wrapText: true }
    cell.border = thinBorder()
  })
  headerRow.height = 22

  // Data
  rows.forEach((row, rIdx) => {
    const excelRow = sheet.getRow(5 + rIdx)
    columns.forEach((col, cIdx) => {
      const cell = excelRow.getCell(cIdx + 1)
      const raw = row[cIdx]
      cell.value = col.type === 'currency' || col.type === 'number' ? Number(raw || 0) : raw ?? '-'
      if (col.type === 'currency') cell.numFmt = '"Rp" #,##0'
      if (col.type === 'number') cell.numFmt = '#,##0'
      cell.alignment = {
        vertical: 'middle',
        horizontal: col.type === 'currency' || col.type === 'number' ? 'right' : 'left',
        wrapText: true,
      }
      cell.border = thinBorder()
      if (rIdx % 2 === 1) {
        cell.fill = { type: 'pattern', pattern: 'solid', fgColor: { argb: 'FFF3F7EE' } }
      }
    })
  })

  // Lebar kolom menyesuaikan isi terpanjang
  columns.forEach((col, idx) => {
    const longest = Math.max(
      String(col.header).length,
      ...rows.map((r) => (col.type === 'currency' ? 14 : String(r[idx] ?? '').length)),
    )
    sheet.getColumn(idx + 1).width = Math.min(Math.max(longest + 3, 10), 48)
  })

  if (rows.length > 0) {
    sheet.autoFilter = { from: { row: 4, column: 1 }, to: { row: 4 + rows.length, column: colCount } }
  }

  const buffer = await workbook.xlsx.writeBuffer()
  const blob = new Blob([buffer], {
    type: 'application/vnd.openxmlformats-officedocument.spreadsheetml.sheet',
  })
  const url = URL.createObjectURL(blob)
  const link = document.createElement('a')
  link.href = url
  link.download = fileName
  link.click()
  URL.revokeObjectURL(url)
}

function thinBorder() {
  const side = { style: 'thin', color: { argb: 'FFD6E2C2' } }
  return { top: side, left: side, bottom: side, right: side }
}
