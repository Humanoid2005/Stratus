import type { ObjectSummary } from '../../models/types'
import { CATEGORY_STYLE, usageByCategory } from '../../utils/files'
import { formatBytes, percent } from '../../utils/format'
import { Panel, ProgressBar } from '../ui/Primitives'

/** Storage by file type: a stacked bar plus one small card per category. */
export function StorageOverview({ files }: { files: ObjectSummary[] }) {
  const usage = usageByCategory(files)
  const total = usage.reduce((sum, [, size]) => sum + size, 0)

  return (
    <Panel className="p-5">
      <div className="mb-4 flex items-end justify-between">
        <div>
          <p className="text-xs text-slate-500">Total stored</p>
          <p className="text-2xl font-semibold tracking-tight text-slate-900">{formatBytes(total)}</p>
        </div>
        <p className="text-xs text-slate-500">{files.length} files</p>
      </div>
      <div className="mb-5 flex h-2.5 w-full overflow-hidden rounded-full bg-slate-100">
        {usage.map(([category, size]) => (
          <div key={category} className={CATEGORY_STYLE[category].bar} style={{ width: `${percent(size, total)}%` }}
            title={`${CATEGORY_STYLE[category].label}: ${formatBytes(size)}`} />
        ))}
      </div>
      <div className="grid grid-cols-2 gap-3 lg:grid-cols-4">
        {usage.slice(0, 4).map(([category, size]) => (
          <div key={category} className="rounded-xl border border-slate-200 p-3">
            <p className="text-xs text-slate-500">{CATEGORY_STYLE[category].label}</p>
            <p className="mt-0.5 mb-2 text-lg font-semibold text-slate-900">{formatBytes(size)}</p>
            <ProgressBar value={percent(size, total)} color={CATEGORY_STYLE[category].bar} />
          </div>
        ))}
        {usage.length === 0 && <p className="col-span-full text-sm text-slate-500">Upload files to see usage by type.</p>}
      </div>
    </Panel>
  )
}
