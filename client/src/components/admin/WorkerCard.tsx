import { HardDrive } from 'lucide-react'
import type { Worker } from '../../models/types'
import { formatBytes, percent, timeAgo } from '../../utils/format'
import { Panel, ProgressBar } from '../ui/Primitives'

/** A storage node: liveness, address, last heartbeat and how much data it holds. */
export function WorkerCard({ worker, clusterUsed }: { worker: Worker; clusterUsed: number }) {
  const alive = worker.status === 'ALIVE'
  return (
    <Panel className={`p-4 transition-colors ${alive ? '' : 'border-rose-200 bg-rose-50/40'}`}>
      <div className="flex items-center gap-3">
        <span className={`flex size-10 items-center justify-center rounded-xl ${alive ? 'bg-slate-900 text-white' : 'bg-rose-100 text-rose-600'}`}>
          <HardDrive className="size-5" />
        </span>
        <div className="min-w-0 flex-1">
          <p className="font-semibold text-slate-900">{worker.id}</p>
          <p className="truncate font-mono text-[11px] text-slate-500">{worker.address}</p>
        </div>
        <span className={`inline-flex items-center gap-1.5 rounded-full px-2 py-0.5 text-[11px] font-semibold ${
          alive ? 'bg-emerald-50 text-emerald-700' : 'bg-rose-100 text-rose-700'}`}>
          <span className="relative flex size-2">
            {alive && <span className="absolute inline-flex size-full animate-ping rounded-full bg-emerald-400 opacity-75" />}
            <span className={`relative inline-flex size-2 rounded-full ${alive ? 'bg-emerald-500' : 'bg-rose-500'}`} />
          </span>
          {worker.status}
        </span>
      </div>

      <div className="mt-4">
        <div className="mb-1.5 flex justify-between text-xs">
          <span className="text-slate-500">Stored</span>
          <span className="font-medium text-slate-800">{formatBytes(worker.used_bytes)}</span>
        </div>
        <ProgressBar value={percent(worker.used_bytes, clusterUsed)} color={alive ? 'bg-blue-500' : 'bg-rose-400'} />
        <div className="mt-3 flex justify-between text-[11px] text-slate-500">
          <span>{percent(worker.used_bytes, clusterUsed)}% of cluster data</span>
          <span>Disk {formatBytes(worker.capacity_bytes)}</span>
        </div>
      </div>
      <p className={`mt-3 border-t border-slate-100 pt-2 text-[11px] ${alive ? 'text-slate-500' : 'text-rose-600'}`}>
        Last heartbeat {timeAgo(worker.last_heartbeat)}
      </p>
    </Panel>
  )
}
