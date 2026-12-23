import { Files, Search } from 'lucide-react'
import { useEffect, useMemo, useState } from 'react'
import { FileDetails } from '../components/files/FileDetails'
import { FileTable } from '../components/files/FileTable'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { Button } from '../components/ui/Button'
import { EmptyState } from '../components/ui/Primitives'
import { TextInput } from '../components/ui/TextInput'
import { useBucketWriteCheck } from '../hooks/useAccess'
import { useFileActions } from '../hooks/useFileActions'
import { useObjects } from '../hooks/useObjects'
import { CATEGORY_STYLE, fileCategory, type FileCategory } from '../utils/files'
import type { PageProps } from './pageProps'

/** Every file the user can read, across buckets, with name-prefix search and type filters. */
export function FilesPage({ buckets, reloadBuckets, dataVersion }: PageProps) {
  const [prefix, setPrefix] = useState('')
  const [query, setQuery] = useState('')
  const [category, setCategory] = useState<FileCategory | null>(null)
  const [selected, setSelected] = useState<string | null>(null)
  const [actionError, setActionError] = useState<string | null>(null)
  const { items, error, reload, loadMore, hasMore, loading } = useObjects(undefined, query || undefined)
  const canDelete = useBucketWriteCheck(buckets)
  const actions = useFileActions(() => { setSelected(null); reload(); reloadBuckets() }, setActionError)

  useEffect(() => {
    if (dataVersion > 0) reload()
  }, [dataVersion, reload])

  // Search is a server-side name prefix, applied shortly after typing stops.
  useEffect(() => {
    const timer = window.setTimeout(() => setQuery(prefix.trim()), 300)
    return () => window.clearTimeout(timer)
  }, [prefix])

  const shown = useMemo(() => (category ? items.filter((i) => fileCategory(i.content_type) === category) : items),
    [items, category])
  const categories = Object.keys(CATEGORY_STYLE) as FileCategory[]

  const chip = (active: boolean) => `rounded-full border px-3 py-1 text-xs font-medium transition-colors ${
    active ? 'border-slate-900 bg-slate-900 text-white' : 'border-slate-200 bg-white text-slate-600 hover:bg-slate-50'}`

  return (
    <PageBody side={selected ? <FileDetails key={selected} objectId={selected} onClose={() => setSelected(null)} onChanged={reload}
      onDeleted={() => { setSelected(null); reload(); reloadBuckets() }} /> : undefined}>
      <PageHeader title="All files" subtitle="Everything you can read, across all of your buckets." />
      <div className="mb-4 flex flex-wrap items-center gap-3">
        <TextInput name="prefix" placeholder="Search by name prefix, e.g. reports/" value={prefix} className="w-72"
          icon={<Search className="size-4" />} onChange={(e) => setPrefix(e.target.value)} />
        <div className="flex flex-wrap gap-1.5">
          <button type="button" className={chip(category === null)} onClick={() => setCategory(null)}>All</button>
          {categories.map((c) => (
            <button key={c} type="button" className={chip(category === c)} onClick={() => setCategory(c)}>
              {CATEGORY_STYLE[c].label}
            </button>
          ))}
        </div>
      </div>
      <div className="mb-4"><Alert error={error ?? actionError} /></div>
      {shown.length === 0 ? (
        <EmptyState icon={<Files className="size-6" />} title={loading ? 'Loading…' : 'No files found'} />
      ) : (
        <FileTable files={shown} showBucket selectedId={selected} onSelect={(f) => setSelected(f.object_id)}
          onDownload={actions.download} onDelete={actions.remove} canDelete={canDelete} />
      )}
      {hasMore && (
        <div className="mt-4 text-center"><Button variant="secondary" onClick={loadMore}>Load more</Button></div>
      )}
    </PageBody>
  )
}
