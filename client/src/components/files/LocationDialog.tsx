import { useEffect, useState } from 'react'
import { bucketApi } from '../../api/bucketApi'
import type { Bucket } from '../../models/types'
import { Modal } from '../ui/Modal'
import { TextInput } from '../ui/TextInput'

export interface Location {
  bucket: string
  /** Folder path ending in "/", or "" for the top of the bucket. */
  folder: string
}

interface Props {
  title: string
  initial: Location
  confirmLabel: string
  onClose: (location: Location | null) => void
}

/** Picks a destination: one of my buckets plus a folder path inside it. */
export function LocationDialog({ title, initial, confirmLabel, onClose }: Props) {
  const [buckets, setBuckets] = useState<Bucket[]>([])
  const [bucket, setBucket] = useState(initial.bucket)
  const [folder, setFolder] = useState(initial.folder)

  useEffect(() => {
    bucketApi.list().then(setBuckets).catch(() => setBuckets([]))
  }, [])

  const writable = buckets.filter((b) => b.permission !== 'READ')
  const choices = writable.some((b) => b.name === initial.bucket) ? writable
    : [{ name: initial.bucket } as Bucket, ...writable]
  const clean = folder.split('/').map((s) => s.trim()).filter(Boolean).join('/')

  return (
    <Modal title={title} confirmLabel={confirmLabel} onCancel={() => onClose(null)}
      onConfirm={() => onClose({ bucket, folder: clean ? `${clean}/` : '' })}>
      <label className="mt-4 flex flex-col gap-1.5 text-sm">
        <span className="text-xs font-medium text-slate-600">Bucket</span>
        <select value={bucket} onChange={(e) => setBucket(e.target.value)}
          className="h-9 rounded-lg border border-slate-200 bg-white px-2 text-sm outline-none focus:border-blue-400">
          {choices.map((b) => <option key={b.name}>{b.name}</option>)}
        </select>
      </label>
      <TextInput name="location-folder" className="mt-3" label="Folder" placeholder="Leave empty for the top of the bucket"
        value={folder} autoFocus autoComplete="off" onChange={(e) => setFolder(e.target.value)} />
      <p className="mt-1.5 text-[11px] text-slate-500">Use / for sub-folders, e.g. reports/2025. Missing folders are created.</p>
    </Modal>
  )
}
