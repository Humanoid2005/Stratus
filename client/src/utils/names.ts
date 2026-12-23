/** "docs/report.pdf", 2 → "docs/report (2).pdf"; names without an extension get the suffix at the end. */
export function keepBothName(name: string, n: number): string {
  const slash = name.lastIndexOf('/') + 1
  const dot = name.lastIndexOf('.')
  const cut = dot > slash ? dot : name.length
  return `${name.slice(0, cut)} (${n})${name.slice(cut)}`
}
