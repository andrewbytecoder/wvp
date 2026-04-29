/** Turn an absolute OS path into a file: URL for <video>/<audio> src (WebView2 / Chromium). */
export function pathToFileUrl(localPath: string): string {
  const norm = localPath.trim().replace(/\\/g, '/')
  if (!norm) return ''
  if (/^[A-Za-z]:\//.test(norm)) {
    return 'file:///' + encodeURI(norm)
  }
  return 'file://' + encodeURI(norm.startsWith('/') ? norm : '/' + norm)
}

export function fileNameFromPath(p: string): string {
  const s = p.replace(/\\/g, '/')
  const i = s.lastIndexOf('/')
  return i >= 0 ? s.slice(i + 1) : s
}
