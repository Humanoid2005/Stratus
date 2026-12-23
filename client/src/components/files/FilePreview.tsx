import { Download, Loader2, X } from 'lucide-react'
import { useEffect, useState } from 'react'
import { objectApi } from '../../api/objectApi'
import type { PreviewFile } from '../../context/previewContext'
import { baseName, previewKind } from '../../utils/files'
import { formatBytes } from '../../utils/format'
import { Button } from '../ui/Button'
import { FileIcon } from './FileIcon'

const MAX_TEXT_BYTES = 2 * 1024 * 1024

/**
 * Full-screen viewer for images, video, audio, PDFs and text. Media load from a signed link, so
 * video streams with Range requests instead of downloading first.
 */
export function FilePreview({ file, onClose }: { file: PreviewFile; onClose: () => void }) {
  const kind = previewKind(file.content_type)
  const [url, setUrl] = useState<string | null>(null)
  const [text, setText] = useState<string | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    if (!kind) return
    objectApi.previewLink(file.object_id).then(async (link) => {
      if (kind !== 'text') return setUrl(link.url)
      if (file.size > MAX_TEXT_BYTES) return setError('This text file is too large to preview. Download it instead.')
      setText(await (await fetch(link.url)).text())
    }).catch((e: Error) => setError(e.message))
  }, [file, kind])

  useEffect(() => {
    const onKey = (e: KeyboardEvent) => e.key === 'Escape' && onClose()
    window.addEventListener('keydown', onKey)
    return () => window.removeEventListener('keydown', onKey)
  }, [onClose])

  const loading = !!kind && !error && url === null && text === null
  return (
    <div className="fixed inset-0 z-50 flex flex-col bg-slate-950/90 backdrop-blur-sm" role="dialog" aria-label={`Preview of ${baseName(file.name)}`}>
      <header className="flex items-center gap-3 px-5 py-3 text-white">
        <FileIcon contentType={file.content_type} />
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-semibold">{baseName(file.name)}</p>
          <p className="text-xs text-slate-400">{file.content_type} · {formatBytes(file.size)}</p>
        </div>
        <Button small variant="secondary" onClick={() => objectApi.download(file.object_id, file.name).catch((e: Error) => setError(e.message))}>
          <Download className="size-3.5" /> Download
        </Button>
        <button type="button" onClick={onClose} title="Close (Esc)" className="rounded-lg p-1.5 text-slate-300 hover:bg-white/10 hover:text-white">
          <X className="size-5" />
        </button>
      </header>
      <div className="flex min-h-0 flex-1 items-center justify-center p-4 pt-0" onMouseDown={(e) => e.target === e.currentTarget && onClose()}>
        {loading && <Loader2 className="size-8 animate-spin text-slate-300" />}
        {error && <Message text={error} />}
        {!kind && <Message text="No preview for this file type. Download it to open it." />}
        {url && kind === 'image' && <img src={url} alt={baseName(file.name)} className="max-h-full max-w-full rounded-lg object-contain shadow-2xl" />}
        {url && kind === 'video' && <video src={url} controls autoPlay className="max-h-full max-w-full rounded-lg shadow-2xl" />}
        {url && kind === 'audio' && <audio src={url} controls autoPlay className="w-full max-w-xl" />}
        {url && kind === 'pdf' && <iframe src={url} title={baseName(file.name)} className="h-full w-full max-w-5xl rounded-lg bg-white" />}
        {text !== null && (
          <pre className="scroll-thin h-full w-full max-w-5xl overflow-auto rounded-lg bg-white p-5 font-mono text-xs leading-relaxed whitespace-pre-wrap text-slate-800">
            {text}
          </pre>
        )}
      </div>
    </div>
  )
}

function Message({ text }: { text: string }) {
  return <p className="rounded-xl bg-white/10 px-5 py-4 text-sm text-slate-200">{text}</p>
}
