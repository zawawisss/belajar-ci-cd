type Status = "aktif" | "nonaktif"

type Produk = {
  readonly id: number
  nama: string
  harga: number
  status: Status
}

const p: Produk = { id: 1, nama: "Sabun Cuci", harga: 20000, status: "aktif" }
console.log(p)
p.id = 2
console.log(p)
