import { FolderPlus } from 'lucide-react'
import { useState, type FormEvent } from 'react'
import { bucketApi } from '../../api/bucketApi'
import { useAction } from '../../hooks/useAction'
import { Alert } from '../ui/Alert'
import { Button } from '../ui/Button'

/** "New bucket" button with a small popover form. */
export function NewBucketButton({ onCreated }: { onCreated: (name: string) => void }) {
  const action = useAction()
  const [open, setOpen] = useState(false)
  const [name, setName] = useState('')

  const submit = async (event: FormEvent) => {
    event.preventDefault()
    const created = await action.run(() => bucketApi.create(name.trim()))
    if (created) {
      setOpen(false)
      setName('')
      onCreated(created.name)
    }
  }

  return (
    <div className="relative">
      <Button variant="secondary" onClick={() => setOpen(!open)}>
        <FolderPlus className="size-4" /> New bucket
      </Button>
      {open && (
        <form onSubmit={submit}
          className="absolute right-0 z-30 mt-2 flex w-72 flex-col gap-3 rounded-xl border border-slate-200 bg-white p-4 shadow-xl">
          <label className="flex flex-col gap-1.5 text-xs font-medium text-slate-600">
            Bucket name
            <input autoFocus value={name} onChange={(e) => setName(e.target.value)} placeholder="e.g. team-photos"
              pattern="[a-z0-9-]{3,63}" required
              className="h-9 rounded-lg border border-slate-200 px-3 text-sm font-normal outline-none focus:border-blue-400 focus:ring-4 focus:ring-blue-100" />
            <span className="font-normal text-slate-400">3-63 characters: a-z, 0-9 and -</span>
          </label>
          <Alert error={action.error} />
          <div className="flex justify-end gap-2">
            <Button small variant="ghost" onClick={() => setOpen(false)}>Cancel</Button>
            <Button small type="submit" disabled={action.busy}>Create</Button>
          </div>
        </form>
      )}
    </div>
  )
}
