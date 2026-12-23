import { setRelativePath } from './files'

/**
 * The files in a drop, walking into dropped folders so "photos/2025/a.jpg" keeps its path
 * (read back with relativePath). Entries are taken before the first await because the
 * browser empties the DataTransfer once the drop event returns.
 */
export async function filesFromDrop(data: DataTransfer): Promise<File[]> {
  const entries = [...data.items].map((item) => item.webkitGetAsEntry?.()).filter((e): e is FileSystemEntry => !!e)
  if (!entries.some((entry) => entry.isDirectory)) return [...data.files]
  const files: File[] = []
  await Promise.all(entries.map((entry) => walk(entry, '', files)))
  return files
}

async function walk(entry: FileSystemEntry, dir: string, out: File[]): Promise<void> {
  if (entry.isFile) {
    const file = await new Promise<File>((resolve, reject) => (entry as FileSystemFileEntry).file(resolve, reject))
    setRelativePath(file, dir + file.name)
    out.push(file)
    return
  }
  const reader = (entry as FileSystemDirectoryEntry).createReader()
  // readEntries returns at most ~100 entries per call; keep reading until it returns none.
  for (;;) {
    const batch = await new Promise<FileSystemEntry[]>((resolve, reject) => reader.readEntries(resolve, reject))
    if (batch.length === 0) return
    await Promise.all(batch.map((child) => walk(child, `${dir}${entry.name}/`, out)))
  }
}
