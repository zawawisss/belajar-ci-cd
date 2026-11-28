function formatId(id: string | number | boolean): string {
  if (typeof id === "number") {
    return "#" + id.toString().padStart(6, "0")
  } else if (typeof id === "boolean") {
    return String(id)
  }
  return id.toUpperCase()
}

console.log(formatId(42))
console.log(formatId("abc"))
console.log(formatId(true))
