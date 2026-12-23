import { useCallback, useState } from 'react'
import { accessApi } from '../api/accessApi'
import { objectApi } from '../api/objectApi'
import { useDialog } from '../context/dialogContext'
import { baseName, relativePath } from '../utils/files'
import { keepBothName } from '../utils/names'

export interface UploadItem {
  id: number
  name: string
  size: number
  progress: number
  status: 'uploading' | 'done' | 'error' | 'skipped'
  error?: string
}

type Conflict = 'replace' | 'keep' | 'skip'

let nextId = 1

/**
 * Uploads files one by one with progress, keeping a visible queue like Drive's upload panel.
 * Files from an uploaded or dropped folder keep their path, e.g. "<prefix>photos/2025/a.jpg".
 * If a name is taken it asks: replace, keep both (adds " (1)") or skip, optionally for the rest.
 */
export function useUploads(onUploaded: () => void) {
  const [items, setItems] = useState<UploadItem[]>([])
  const dialog = useDialog()

  const update = (id: number, patch: Partial<UploadItem>) =>
    setItems((current) => current.map((item) => (item.id === id ? { ...item, ...patch } : item)))

  const upload = useCallback(async (files: File[], bucket: string | undefined, prefix: string,
    metadata?: Record<string, string>) => {
    const queued = files.map((file) => ({ file, item: { id: nextId++, name: prefix + relativePath(file), size: file.size,
      progress: 0, status: 'uploading' as UploadItem['status'] } }))
    setItems((current) => [...queued.map((q) => q.item), ...current])
    const target = bucket ?? (await accessApi.get({}).catch(() => null))?.bucket
    let always: Conflict | null = null
    for (const [index, { file, item }] of queued.entries()) {
      try {
        let name = item.name
        let replace = false
        if (target && (await objectApi.exists(target, name))) {
          const choice = always ?? await askConflict(name, queued.length - index - 1)
          if (choice === 'skip') {
            update(item.id, { status: 'skipped' })
            continue
          }
          replace = choice === 'replace'
          if (choice === 'keep') name = await freeName(target, name)
          update(item.id, { name })
        }
        await objectApi.upload(file, { name, bucket, metadata, replace }, (progress) => update(item.id, { progress }))
        update(item.id, { progress: 1, status: 'done' })
        onUploaded()
      } catch (e) {
        update(item.id, { status: 'error', error: e instanceof Error ? e.message : String(e) })
      }
    }

    async function askConflict(name: string, remaining: number): Promise<Conflict> {
      const answer = await dialog.choose({
        title: `${baseName(name)} already exists`,
        message: `There is already a file named ${name} here.`,
        choices: [
          { label: 'Replace', value: 'replace' },
          { label: 'Keep both', value: 'keep' },
          { label: 'Skip', value: 'skip', variant: 'ghost' },
        ],
        applyToAllLabel: remaining > 0 ? `Do this for the other conflicts in this upload (${remaining} more file${remaining === 1 ? '' : 's'})` : undefined,
      })
      const choice = (answer?.value ?? 'skip') as Conflict
      if (answer?.all) always = choice
      return choice
    }
  }, [onUploaded, dialog])

  const clear = useCallback(() => setItems((current) => current.filter((i) => i.status === 'uploading')), [])

  return { items, upload, clear }
}

/** The first "name (n).ext" that is not taken. */
async function freeName(bucket: string, name: string): Promise<string> {
  for (let n = 1; n < 1000; n++) {
    const candidate = keepBothName(name, n)
    if (!(await objectApi.exists(bucket, candidate))) return candidate
  }
  return keepBothName(name, Date.now())
}
