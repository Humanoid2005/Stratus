import { Grid3x3 } from 'lucide-react'
import { useEffect, useState } from 'react'
import { adminApi } from '../../api/adminApi'
import type { ChunkLocation, Worker } from '../../models/types'
import { formatBytes } from '../../utils/format'
import { Alert } from '../ui/Alert'
import { EmptyState, Panel, SectionTitle } from '../ui/Primitives'

const CELL: Record<string, string> = {
  OK: 'bg-emerald-500 shadow-emerald-200',
  CORRUPT: 'bg-rose-500 shadow-rose-200',
  STALE: 'bg-amber-400 shadow-amber-200',
  PENDING: 'bg-amber-300 shadow-amber-100',
}

interface Props {
  workers: Worker[]
  tick: number
}

const LIMIT = 200

/**
 * Grid of chunks (rows) by workers (columns) across the whole cluster: where each copy lives and its
 * state, chunks missing healthy copies first. Objects show only as a short ID, never a name, since
 * admins may not see user data. Refreshes with the cluster status, so failures show up live.
 */
export function ChunkMap({ workers, tick }: Props) {
  const [chunks, setChunks] = useState<ChunkLocation[] | null>(null)
  const [error, setError] = useState<string | null>(null)

  useEffect(() => {
    adminApi.chunkMap(LIMIT).then((c) => { setChunks(c); setError(null) }).catch((e: Error) => setError(e.message))
  }, [tick])

  return (
    <Panel className="p-5">
      <SectionTitle title="Chunk placement" action={
        <span className="text-xs text-slate-500">
          {chunks?.length === LIMIT ? `First ${LIMIT} chunks: unhealthy first, then newest` : 'All chunks, unhealthy first'}
        </span>} />
      <Alert error={error} />
      {!chunks || chunks.length === 0 ? (
        <EmptyState icon={<Grid3x3 className="size-6" />} title="No chunks stored yet" />
      ) : (
        <div className="scroll-thin max-h-96 overflow-auto">
          <table className="text-xs">
            <thead className="sticky top-0 bg-white">
              <tr>
                <th className="px-2 py-2 text-left font-medium text-slate-500">Object · chunk</th>
                <th className="px-2 py-2 text-left font-medium text-slate-500">Size → stored</th>
                {workers.map((w) => (
                  <th key={w.id} className={`px-2 py-2 text-center font-medium ${w.status === 'ALIVE' ? 'text-slate-600' : 'text-rose-500'}`}>
                    {w.id}
                  </th>
                ))}
              </tr>
            </thead>
            <tbody>
              {chunks.map((chunk) => (
                <tr key={`${chunk.object_ref}-${chunk.idx}`}>
                  <td className="px-2 py-1.5 font-mono whitespace-nowrap text-slate-700">{chunk.object_ref} · #{chunk.idx}</td>
                  <td className="px-2 py-1.5 whitespace-nowrap text-slate-500">
                    {formatBytes(chunk.size)} → {formatBytes(chunk.stored_size)}
                    {chunk.codec === 'zstd' && <span className="ml-1.5 rounded bg-violet-50 px-1 text-[10px] font-medium text-violet-600">zstd</span>}
                  </td>
                  {workers.map((w) => {
                    const replica = chunk.replicas.find((r) => r.worker_id === w.id)
                    return (
                      <td key={w.id} className="px-2 py-1.5 text-center">
                        {replica ? (
                          <span title={`${replica.status} on ${w.id}${w.status === 'DEAD' ? ' (worker down)' : ''}`}
                            className={`inline-block size-5 rounded-md shadow-sm ${CELL[replica.status] ?? 'bg-slate-300'} ${w.status === 'DEAD' ? 'opacity-35' : ''}`} />
                        ) : <span className="inline-block size-5 rounded-md border border-dashed border-slate-200" />}
                      </td>
                    )
                  })}
                </tr>
              ))}
            </tbody>
          </table>
        </div>
      )}
      <div className="mt-4 flex flex-wrap gap-4 text-[11px] text-slate-500">
        {Object.entries({ OK: 'Healthy copy', CORRUPT: 'Corrupt', STALE: 'Stale / pending' }).map(([key, label]) => (
          <span key={key} className="flex items-center gap-1.5"><span className={`size-3 rounded ${CELL[key]}`} />{label}</span>
        ))}
        <span className="flex items-center gap-1.5"><span className="size-3 rounded bg-emerald-500 opacity-35" />On a DEAD worker</span>
      </div>
    </Panel>
  )
}
