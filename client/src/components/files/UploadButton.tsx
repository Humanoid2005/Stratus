import { FolderUp, Upload } from 'lucide-react'
import { useRef } from 'react'
import { Button } from '../ui/Button'

interface Props {
  onFiles: (files: File[]) => void
  label?: string
  /** Pick a whole folder instead of files; each file keeps its path inside the folder. */
  folder?: boolean
}

/** "Upload" button that opens the file picker (multiple files), or the folder picker. */
export function UploadButton({ onFiles, label, folder = false }: Props) {
  const input = useRef<HTMLInputElement | null>(null)
  return (
    <>
      <input type="file" multiple hidden
        ref={(el) => {
          input.current = el
          if (el) el.webkitdirectory = folder
        }}
        onChange={(e) => {
          const files = [...(e.target.files ?? [])]
          e.target.value = ''
          if (files.length > 0) onFiles(files)
        }} />
      <Button variant={folder ? 'secondary' : 'primary'} onClick={() => input.current?.click()}>
        {folder ? <FolderUp className="size-4" /> : <Upload className="size-4" />} {label ?? (folder ? 'Upload folder' : 'Upload')}
      </Button>
    </>
  )
}
