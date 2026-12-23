// Which screen is shown. The app has no URL router; navigation is this small state machine.

export type View =
  | { page: 'home' }
  | { page: 'bucket'; bucket: string; prefix: string }
  | { page: 'files' }
  | { page: 'shared' }
  | { page: 'keys' }
  | { page: 'cluster' }
  | { page: 'admin-buckets' }
  | { page: 'users' }

export type Navigate = (view: View) => void
