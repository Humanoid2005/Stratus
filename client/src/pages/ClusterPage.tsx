import { CircleAlert, CircleCheck, Database, Files, Layers, Server } from 'lucide-react'
import { ChunkMap } from '../components/admin/ChunkMap'
import { HealthRing } from '../components/admin/HealthRing'
import { StatCard } from '../components/admin/StatCard'
import { WorkerCard } from '../components/admin/WorkerCard'
import { PageBody } from '../components/layout/PageBody'
import { PageHeader } from '../components/layout/PageHeader'
import { Alert } from '../components/ui/Alert'
import { SectionTitle } from '../components/ui/Primitives'
import { useClusterStatus } from '../hooks/useClusterStatus'
import type { SystemStatus } from '../models/types'
import { formatBytes } from '../utils/format'

function LiveBadge() {
  return (
    <span className="inline-flex items-center gap-2 rounded-full border border-emerald-200 bg-emerald-50 px-3 py-1 text-xs font-medium text-emerald-700">
      <span className="relative flex size-2">
        <span className="absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-75" />
        <span className="relative inline-flex size-2 rounded-full bg-emerald-500" />
      </span>
      Live · every 3s
    </span>
  )
}

function Issues({ status }: { status: SystemStatus }) {
  const dead = status.workers.filter((w) => w.status === 'DEAD').length
  const issues = [
    dead > 0 && `${dead} worker${dead > 1 ? 's' : ''} down`,
    status.under_replicated_chunks > 0 && `${status.under_replicated_chunks} under-replicated chunks (repair runs every 10s)`,
    status.corrupt_replicas > 0 && `${status.corrupt_replicas} corrupt copies awaiting repair`,
    status.stale_replicas > 0 && `${status.stale_replicas} stale copies`,
  ].filter(Boolean)
  const ok = issues.length === 0
  return (
    <div className={`flex items-start gap-3 rounded-2xl border px-4 py-3 text-sm ${
      ok ? 'border-emerald-200 bg-emerald-50 text-emerald-800' : 'border-amber-200 bg-amber-50 text-amber-800'}`}>
      {ok ? <CircleCheck className="mt-0.5 size-4" /> : <CircleAlert className="mt-0.5 size-4" />}
      <span>{ok ? `All chunks have ${status.replication_factor} healthy copies on live workers.` : issues.join(' · ')}</span>
    </div>
  )
}

/** Admin dashboard: replication health, headline numbers, workers and chunk placement (FR-A07, FR-A08). */
export function ClusterPage() {
  const { status, error, tick } = useClusterStatus()

  if (!status) return <PageBody><Alert error={error} message={error ? null : 'Loading cluster status…'} /></PageBody>

  const physical = status.workers.reduce((sum, w) => sum + w.used_bytes, 0)
  const alive = status.workers.filter((w) => w.status === 'ALIVE').length
  const overhead = status.total_bytes > 0 ? (physical / status.total_bytes).toFixed(2) : '—'

  return (
    <PageBody>
      <PageHeader title="Cluster" subtitle="Storage nodes, replication and data integrity." actions={<LiveBadge />} />
      <div className="flex flex-col gap-6">
        <Alert error={error} />
        <Issues status={status} />
        <div className="grid gap-4 xl:grid-cols-[minmax(320px,1.2fr)_repeat(4,1fr)] md:grid-cols-2">
          <HealthRing status={status} />
          <StatCard icon={<Files className="size-4" />} label="Objects" value={`${status.objects}`} hint={`${status.total_chunks} chunks`} />
          <StatCard icon={<Database className="size-4" />} label="Logical data" value={formatBytes(status.total_bytes)}
            hint="What users uploaded" accent="from-violet-400 to-indigo-600" />
          <StatCard icon={<Layers className="size-4" />} label="Physical stored" value={formatBytes(physical)}
            hint={`${overhead}× after replication + compression`} accent="from-amber-400 to-orange-500" />
          <StatCard icon={<Server className="size-4" />} label="Workers alive" value={`${alive} / ${status.workers.length}`}
            hint="Heartbeat timeout 10s" accent={alive === status.workers.length ? 'from-emerald-400 to-teal-600' : 'from-rose-400 to-red-600'} />
        </div>

        <div>
          <SectionTitle title="Storage nodes" />
          <div className="grid gap-4 md:grid-cols-2 xl:grid-cols-4">
            {status.workers.map((w) => <WorkerCard key={w.id} worker={w} clusterUsed={physical} />)}
          </div>
        </div>

        <ChunkMap workers={status.workers} tick={tick} />
      </div>
    </PageBody>
  )
}
