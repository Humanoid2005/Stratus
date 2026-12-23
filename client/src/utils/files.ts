import type { ObjectSummary } from '../models/types'

export type FileCategory = 'document' | 'image' | 'video' | 'audio' | 'archive' | 'code' | 'other'

export const CATEGORY_STYLE: Record<FileCategory, { label: string; bar: string; tint: string; text: string }> = {
  document: { label: 'Documents', bar: 'bg-blue-500', tint: 'bg-blue-50', text: 'text-blue-600' },
  image: { label: 'Images', bar: 'bg-rose-500', tint: 'bg-rose-50', text: 'text-rose-600' },
  video: { label: 'Videos', bar: 'bg-violet-500', tint: 'bg-violet-50', text: 'text-violet-600' },
  audio: { label: 'Audio', bar: 'bg-amber-500', tint: 'bg-amber-50', text: 'text-amber-600' },
  archive: { label: 'Archives', bar: 'bg-emerald-500', tint: 'bg-emerald-50', text: 'text-emerald-600' },
  code: { label: 'Code & data', bar: 'bg-cyan-500', tint: 'bg-cyan-50', text: 'text-cyan-600' },
  other: { label: 'Other', bar: 'bg-slate-400', tint: 'bg-slate-100', text: 'text-slate-500' },
}

const ARCHIVES = ['zip', 'gzip', 'x-tar', 'x-7z', 'rar', 'bzip', 'x-xz', 'zstd']
const CODE = ['json', 'xml', 'javascript', 'csv', 'yaml', 'x-sh', 'sql']

export function fileCategory(contentType: string): FileCategory {
  const type = contentType.toLowerCase()
  if (type.startsWith('image/')) return 'image'
  if (type.startsWith('video/')) return 'video'
  if (type.startsWith('audio/')) return 'audio'
  if (ARCHIVES.some((a) => type.includes(a))) return 'archive'
  if (CODE.some((c) => type.includes(c))) return 'code'
  if (type.startsWith('text/') || type.includes('pdf') || type.includes('word') || type.includes('sheet')
    || type.includes('presentation') || type.includes('document')) return 'document'
  return 'other'
}

export type PreviewKind = 'image' | 'video' | 'audio' | 'pdf' | 'text'

const TEXT_TYPES = ['json', 'xml', 'javascript', 'csv', 'yaml', 'x-sh', 'sql', 'markdown']

/** How the browser can show this file, or null if it cannot (FR-U44). */
export function previewKind(contentType: string): PreviewKind | null {
  const type = contentType.toLowerCase()
  if (type.startsWith('image/')) return 'image'
  if (type.startsWith('video/')) return 'video'
  if (type.startsWith('audio/')) return 'audio'
  if (type.includes('pdf')) return 'pdf'
  if (type.startsWith('text/') || TEXT_TYPES.some((t) => type.includes(t))) return 'text'
  return null
}

/** The last path segment of an object name, e.g. "docs/a/b.pdf" → "b.pdf". */
export function baseName(name: string): string {
  return name.split('/').filter(Boolean).pop() ?? name
}

/** The folder part of an object name or folder path: "a/b/c.txt" → "a/b/", "a/b/" → "a/", "c.txt" → "". */
export function parentPath(name: string): string {
  const trimmed = name.endsWith('/') ? name.slice(0, -1) : name
  return trimmed.slice(0, trimmed.lastIndexOf('/') + 1)
}

/** Relative paths of files taken from a dropped folder (File.webkitRelativePath is read-only). */
const droppedPaths = new WeakMap<File, string>()

export function setRelativePath(file: File, path: string) {
  droppedPaths.set(file, path)
}

/** "photos/2025/a.jpg" for a file from an uploaded or dropped folder, otherwise just its name. */
export function relativePath(file: File): string {
  return droppedPaths.get(file) || file.webkitRelativePath || file.name
}

/** A folder marker is an empty object whose name ends in "/"; it keeps an empty folder visible. */
export function isFolderMarker(item: ObjectSummary): boolean {
  return item.name.endsWith('/')
}

export interface FolderEntry {
  name: string
  path: string
  count: number
  size: number
}

/**
 * Splits objects under `prefix` into virtual folders (next "/" segment) and files directly
 * inside it, the way Drive shows nested names. Folder markers create a folder but are not
 * counted as files.
 */
export function splitFolders(items: ObjectSummary[], prefix: string) {
  const folders = new Map<string, FolderEntry>()
  const files: ObjectSummary[] = []
  for (const item of items) {
    if (!item.name.startsWith(prefix)) continue
    const rest = item.name.slice(prefix.length)
    if (rest === '') continue // the marker of the folder being shown
    const slash = rest.indexOf('/')
    if (slash < 0) {
      files.push(item)
      continue
    }
    const name = rest.slice(0, slash)
    const folder = folders.get(name) ?? { name, path: `${prefix}${name}/`, count: 0, size: 0 }
    if (!isFolderMarker(item)) {
      folder.count++
      folder.size += item.size
    }
    folders.set(name, folder)
  }
  return { folders: [...folders.values()].sort((a, b) => a.name.localeCompare(b.name)), files }
}

/** Total size per category, largest first. */
export function usageByCategory(items: ObjectSummary[]) {
  const totals = new Map<FileCategory, number>()
  items.forEach((item) => {
    const category = fileCategory(item.content_type)
    totals.set(category, (totals.get(category) ?? 0) + item.size)
  })
  return [...totals.entries()].sort((a, b) => b[1] - a[1])
}
