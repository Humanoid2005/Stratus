import { useCallback, useState } from 'react'
import { useBuckets } from '../../hooks/useBuckets'
import { useUploads } from '../../hooks/useUploads'
import type { View } from '../../models/view'
import { AdminBucketsPage } from '../../pages/AdminBucketsPage'
import { BucketPage } from '../../pages/BucketPage'
import { ClusterPage } from '../../pages/ClusterPage'
import { FilesPage } from '../../pages/FilesPage'
import { HomePage } from '../../pages/HomePage'
import { KeysPage } from '../../pages/KeysPage'
import { SharedPage } from '../../pages/SharedPage'
import type { PageProps } from '../../pages/pageProps'
import { UsersPage } from '../../pages/UsersPage'
import { UploadQueue } from '../files/UploadQueue'
import { Sidebar } from './Sidebar'

/** Signed-in layout: sidebar, the current page and the floating upload queue. */
export function AppShell() {
  const [view, setView] = useState<View>({ page: 'home' })
  const [dataVersion, setDataVersion] = useState(0)
  const { buckets, reload: reloadBuckets } = useBuckets()

  const onUploaded = useCallback(() => {
    setDataVersion((v) => v + 1)
    reloadBuckets()
  }, [reloadBuckets])
  const uploads = useUploads(onUploaded)

  const props: PageProps = { navigate: setView, buckets, reloadBuckets, dataVersion,
    upload: (files, bucket, prefix) => { uploads.upload(files, bucket, prefix) } }

  return (
    <div className="flex h-screen overflow-hidden">
      <Sidebar view={view} navigate={setView} buckets={buckets} />
      <div className="flex min-w-0 flex-1 bg-white/60 backdrop-blur-sm">
        {view.page === 'home' && <HomePage {...props} />}
        {view.page === 'bucket' && <BucketPage key={`${view.bucket}/${view.prefix}`} {...props} bucket={view.bucket} prefix={view.prefix} />}
        {view.page === 'files' && <FilesPage {...props} />}
        {view.page === 'shared' && <SharedPage {...props} />}
        {view.page === 'keys' && <KeysPage />}
        {view.page === 'cluster' && <ClusterPage />}
        {view.page === 'admin-buckets' && <AdminBucketsPage />}
        {view.page === 'users' && <UsersPage />}
      </div>
      <UploadQueue items={uploads.items} onClear={uploads.clear} />
    </div>
  )
}
