export type Tone = 'blue' | 'green' | 'red' | 'amber' | 'slate'

/** Colour for a status or permission label. */
export function statusTone(status: string): Tone {
  if (['OK', 'ALIVE', 'OWNER'].includes(status)) return 'green'
  if (['CORRUPT', 'DEAD'].includes(status)) return 'red'
  if (['STALE', 'PENDING'].includes(status)) return 'amber'
  if (['WRITE', 'ADMIN'].includes(status)) return 'blue'
  return 'slate'
}
