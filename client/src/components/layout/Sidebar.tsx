import { Cloud, Database, Files, FolderClosed, HardDrive, Home, KeyRound, LogOut, Server, UserRoundPlus, Users } from 'lucide-react'
import type { ReactNode } from 'react'
import { useAuth } from '../../context/authContext'
import type { Bucket } from '../../models/types'
import type { Navigate, View } from '../../models/view'
import { formatBytes } from '../../utils/format'
import { Avatar, ProgressBar } from '../ui/Primitives'

interface Props {
  view: View
  navigate: Navigate
  buckets: Bucket[]
}

function NavItem({ icon, label, active, onClick }: { icon: ReactNode; label: string; active: boolean; onClick: () => void }) {
  return (
    <button type="button" onClick={onClick}
      className={`flex w-full items-center gap-2.5 rounded-lg px-2.5 py-1.5 text-sm transition-colors ${
        active ? 'bg-slate-100 font-medium text-slate-900 shadow-[inset_0_0_0_1px_rgb(226_232_240)]' : 'text-slate-600 hover:bg-slate-50'
      }`}>
      <span className="text-slate-500">{icon}</span>
      <span className="truncate">{label}</span>
    </button>
  )
}

/** Left navigation: pages, the bucket tree, storage used and the signed-in user. */
export function Sidebar({ view, navigate, buckets }: Props) {
  const { user, logout } = useAuth()
  const used = buckets.reduce((sum, b) => sum + b.used_bytes, 0)
  const isAdmin = user?.role === 'ADMIN'
  const icon = 'size-4'

  return (
    <aside className="flex h-full w-60 shrink-0 flex-col border-r border-slate-200 bg-white">
      <div className="flex items-center gap-2 px-5 py-5">
        <span className="flex size-7 items-center justify-center rounded-lg bg-gradient-to-br from-sky-400 to-blue-600 text-white">
          <Cloud className="size-4" />
        </span>
        <span className="text-base font-semibold tracking-tight text-slate-900">Stratus</span>
      </div>

      <nav className="scroll-thin flex-1 space-y-0.5 overflow-y-auto px-3">
        <NavItem icon={<Home className={icon} />} label="Home" active={view.page === 'home'} onClick={() => navigate({ page: 'home' })} />
        <NavItem icon={<Files className={icon} />} label="All files" active={view.page === 'files'} onClick={() => navigate({ page: 'files' })} />
        <NavItem icon={<UserRoundPlus className={icon} />} label="Shared with me" active={view.page === 'shared'}
          onClick={() => navigate({ page: 'shared' })} />
        <div className="pt-3 pb-1 pl-2.5 text-[11px] font-medium uppercase tracking-wide text-slate-400">Buckets</div>
        <div className="ml-4 border-l border-slate-200 pl-2">
          {buckets.map((bucket) => (
            <NavItem key={bucket.name} icon={<FolderClosed className="size-3.5" />} label={bucket.name}
              active={view.page === 'bucket' && view.bucket === bucket.name}
              onClick={() => navigate({ page: 'bucket', bucket: bucket.name, prefix: '' })} />
          ))}
        </div>
        <div className="pt-3" />
        <NavItem icon={<KeyRound className={icon} />} label="API keys" active={view.page === 'keys'} onClick={() => navigate({ page: 'keys' })} />
        {isAdmin && (
          <>
            <div className="pt-3 pb-1 pl-2.5 text-[11px] font-medium uppercase tracking-wide text-slate-400">Admin</div>
            <NavItem icon={<Server className={icon} />} label="Cluster" active={view.page === 'cluster'} onClick={() => navigate({ page: 'cluster' })} />
            <NavItem icon={<Database className={icon} />} label="Buckets" active={view.page === 'admin-buckets'} onClick={() => navigate({ page: 'admin-buckets' })} />
            <NavItem icon={<Users className={icon} />} label="Users" active={view.page === 'users'} onClick={() => navigate({ page: 'users' })} />
          </>
        )}
      </nav>

      <div className="mx-3 mb-3 rounded-xl border border-slate-200 bg-slate-50 p-3">
        <div className="mb-2 flex items-center gap-2 text-xs font-medium text-slate-600">
          <HardDrive className="size-3.5" /> Storage used
        </div>
        <ProgressBar value={Math.min(100, (used / (1 << 30)) * 100)} />
        <p className="mt-1.5 text-xs text-slate-500">{formatBytes(used)} across {buckets.length} buckets</p>
      </div>

      <div className="flex items-center gap-2.5 border-t border-slate-200 px-4 py-3">
        <Avatar name={user?.username ?? '?'} />
        <div className="min-w-0 flex-1">
          <p className="truncate text-sm font-medium text-slate-900">{user?.username}</p>
          <p className="truncate text-xs text-slate-500" title={user?.email ?? undefined}>
            {user?.email ?? (isAdmin ? 'Administrator' : 'Member')}
          </p>
        </div>
        <button type="button" onClick={logout} title="Sign out" className="rounded-md p-1.5 text-slate-400 hover:bg-slate-100 hover:text-slate-700">
          <LogOut className="size-4" />
        </button>
      </div>
    </aside>
  )
}
