import { File, FileArchive, FileCode, FileImage, FileMusic, FileText, FileVideo } from 'lucide-react'
import { CATEGORY_STYLE, fileCategory, type FileCategory } from '../../utils/files'

const ICONS: Record<FileCategory, typeof File> = {
  document: FileText,
  image: FileImage,
  video: FileVideo,
  audio: FileMusic,
  archive: FileArchive,
  code: FileCode,
  other: File,
}

/** Tinted file-type icon based on the content type. */
export function FileIcon({ contentType, large = false }: { contentType: string; large?: boolean }) {
  const category = fileCategory(contentType)
  const Icon = ICONS[category]
  const style = CATEGORY_STYLE[category]
  return (
    <span className={`inline-flex shrink-0 items-center justify-center rounded-xl ${style.tint} ${style.text} ${
      large ? 'size-20' : 'size-9'
    }`}>
      <Icon className={large ? 'size-9' : 'size-[18px]'} strokeWidth={1.75} />
    </span>
  )
}
