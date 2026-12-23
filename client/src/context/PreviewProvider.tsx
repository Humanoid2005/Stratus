import { useState, type ReactNode } from 'react'
import { FilePreview } from '../components/files/FilePreview'
import { PreviewContext, type PreviewFile } from './previewContext'

/** Holds which file, if any, is being previewed. */
export function PreviewProvider({ children }: { children: ReactNode }) {
  const [file, setFile] = useState<PreviewFile | null>(null)
  return (
    <PreviewContext.Provider value={setFile}>
      {children}
      {file && <FilePreview key={file.object_id} file={file} onClose={() => setFile(null)} />}
    </PreviewContext.Provider>
  )
}
