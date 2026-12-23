import { createContext, useContext } from 'react'
import type { ObjectSummary } from '../models/types'

export type PreviewFile = Pick<ObjectSummary, 'object_id' | 'name' | 'content_type' | 'size'>

/** Opens the full-screen preview for a file (FR-U44). */
export const PreviewContext = createContext<((file: PreviewFile) => void) | null>(null)

export function usePreview(): (file: PreviewFile) => void {
  const open = useContext(PreviewContext)
  if (!open) throw new Error('usePreview must be used inside PreviewProvider')
  return open
}
