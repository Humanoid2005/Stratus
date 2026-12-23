import type { Bucket } from '../models/types'
import type { Navigate } from '../models/view'

/** What the app shell gives every page. */
export interface PageProps {
  navigate: Navigate
  buckets: Bucket[]
  reloadBuckets: () => void
  /** Uploads files in the background; the shell shows progress. */
  upload: (files: File[], bucket: string | undefined, prefix: string) => void
  /** Increases whenever an upload finishes, so lists can refresh. */
  dataVersion: number
}
