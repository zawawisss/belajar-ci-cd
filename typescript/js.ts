interface User {
  id: number
  nama: string
  role: "admin" | "user" | "guru"
  email?: string
}

function sapaUser(u: User): string {
  return `Halo ${u.nama} (${u.role})`
}

const u: User = { id: 1, nama: "zawawi", role: "guru" }
console.log(sapaUser(u))
