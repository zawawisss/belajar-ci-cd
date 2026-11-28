type Produk = {
  id: number
  nama: string
  harga: number
}

const p: Produk = { id: 2, nama: "Buku tulis", harga: 15000 }
function update(produk: Produk, ubah: Partial<Produk>): Produk {
  return { ...produk, ...ubah }
}

console.log(update(p, { harga: 18000 }))
