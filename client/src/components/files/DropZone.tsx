import { UploadCloud } from 'lucide-react'
import { useState, type DragEvent, type ReactNode } from 'react'
import { filesFromDrop } from '../../utils/dropFiles'

interface Props {
  label: string
  onFiles: (files: File[]) => void
  children: ReactNode
  /** Ignore drops (e.g. no WRITE permission here). */
  disabled?: boolean
}

/** Wraps a page area so files or folders can be dropped anywhere on it; shows an overlay while dragging. */
export function DropZone({ label, onFiles, children, disabled = false }: Props) {
  const [dragging, setDragging] = useState(false)

  const hasFiles = (e: DragEvent) => !disabled && e.dataTransfer.types.includes('Files')

  const onDrop = (e: DragEvent) => {
    e.preventDefault()
    setDragging(false)
    if (disabled) return
    filesFromDrop(e.dataTransfer).then((files) => {
      if (files.length > 0) onFiles(files)
    })
  }

  return (
    <div className="relative"
      onDragOver={(e) => { if (hasFiles(e)) { e.preventDefault(); setDragging(true) } }}
      onDragLeave={(e) => { if (!e.currentTarget.contains(e.relatedTarget as Node)) setDragging(false) }}
      onDrop={onDrop}>
      {children}
      {dragging && (
        <div className="pointer-events-none absolute inset-0 z-30 flex items-center justify-center rounded-2xl border-2 border-dashed border-blue-400 bg-blue-50/80 backdrop-blur-sm">
          <div className="flex flex-col items-center gap-2 text-blue-700">
            <UploadCloud className="size-10" />
            <p className="text-sm font-medium">{label}</p>
          </div>
        </div>
      )}
    </div>
  )
}
