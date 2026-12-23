import { Download, Eye, Trash2 } from 'lucide-react'
import { usePreview } from '../../context/previewContext'
import type { ObjectSummary } from '../../models/types'
import { baseName, CATEGORY_STYLE, fileCategory, previewKind } from '../../utils/files'
import { formatBytes, formatDate } from '../../utils/format'
import { Avatar } from '../ui/Primitives'
import { FileIcon } from './FileIcon'

interface Props {
  files: ObjectSummary[]
  selectedId?: string | null
  showBucket?: boolean
  /** Adds a "Shared by" column (shared-with-me listing). */
  showSharedBy?: boolean
  onSelect: (file: ObjectSummary) => void
  onDownload: (file: ObjectSummary) => void
  onDelete: (file: ObjectSummary) => void
  /** Hides the delete button for files I cannot delete (default: all can be deleted). */
  canDelete?: (file: ObjectSummary) => boolean
}

/**
 * Drive-style file list: icon, name and size, type, bucket, who shared it, date and row actions.
 * Double-click (or the eye button) previews files the browser can show.
 */
export function FileTable({ files, selectedId, showBucket = false, showSharedBy = false, onSelect, onDownload, onDelete,
  canDelete = () => true }: Props) {
  const preview = usePreview()
  const head = 'px-3 py-2.5 text-left text-xs font-medium text-slate-500'
  return (
    <div className="overflow-x-auto rounded-xl border border-slate-200">
      <table className="w-full text-sm">
        <thead className="bg-slate-50/80">
          <tr>
            <th className={head}>Name</th>
            <th className={head}>Type</th>
            {showBucket && <th className={head}>Bucket</th>}
            {showSharedBy && <th className={head}>Shared by</th>}
            <th className={head}>{showSharedBy ? 'Shared' : 'Uploaded'}</th>
            <th className={`${head} text-right`}>Actions</th>
          </tr>
        </thead>
        <tbody className="divide-y divide-slate-100">
          {files.map((file) => {
            const category = CATEGORY_STYLE[fileCategory(file.content_type)]
            const selected = file.object_id === selectedId
            return (
              <tr key={file.object_id} onClick={() => onSelect(file)}
                onDoubleClick={() => previewKind(file.content_type) && preview(file)}
                className={`cursor-pointer transition-colors ${selected ? 'bg-blue-50/70' : 'hover:bg-slate-50'}`}>
                <td className="px-3 py-2.5">
                  <div className="flex items-center gap-3">
                    <FileIcon contentType={file.content_type} />
                    <div className="min-w-0">
                      <p className="truncate font-medium text-slate-900" title={file.name}>{baseName(file.name)}</p>
                      <p className="text-xs text-slate-500">{formatBytes(file.size)}</p>
                    </div>
                  </div>
                </td>
                <td className="px-3 py-2.5">
                  <span className={`inline-flex items-center gap-1 rounded-md border border-slate-200 bg-white px-1.5 py-0.5 text-[11px] font-medium ${category.text}`}>
                    <span className={`size-1 rounded-full ${category.bar}`} />{category.label}
                  </span>
                </td>
                {showBucket && <td className="px-3 py-2.5 font-mono text-xs text-slate-600">{file.bucket}</td>}
                {showSharedBy && (
                  <td className="px-3 py-2.5">
                    {file.shared_by ? (
                      <span className="flex items-center gap-2 text-slate-700">
                        <Avatar name={file.shared_by} size="sm" />{file.shared_by}
                      </span>
                    ) : <span className="text-xs text-slate-400">Deleted user</span>}
                  </td>
                )}
                <td className="px-3 py-2.5 text-slate-600">{formatDate(file.shared_at ?? file.created_at)}</td>
                <td className="px-3 py-2.5">
                  <div className="flex justify-end gap-1">
                    {previewKind(file.content_type) && (
                      <button type="button" title="Preview" onClick={(e) => { e.stopPropagation(); preview(file) }}
                        className="rounded-lg border border-slate-200 bg-white p-1.5 text-slate-500 hover:bg-slate-50 hover:text-slate-800">
                        <Eye className="size-3.5" />
                      </button>
                    )}
                    <button type="button" title="Download" onClick={(e) => { e.stopPropagation(); onDownload(file) }}
                      className="rounded-lg border border-slate-200 bg-white p-1.5 text-slate-500 hover:bg-slate-50 hover:text-slate-800">
                      <Download className="size-3.5" />
                    </button>
                    {canDelete(file) && (
                      <button type="button" title="Delete" onClick={(e) => { e.stopPropagation(); onDelete(file) }}
                        className="rounded-lg border border-slate-200 bg-white p-1.5 text-slate-500 hover:border-rose-200 hover:bg-rose-50 hover:text-rose-600">
                        <Trash2 className="size-3.5" />
                      </button>
                    )}
                  </div>
                </td>
              </tr>
            )
          })}
        </tbody>
      </table>
    </div>
  )
}
