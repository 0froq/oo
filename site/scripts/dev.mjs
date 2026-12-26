import { createReadStream } from 'node:fs'
import { stat } from 'node:fs/promises'
import { createServer } from 'node:http'
import { extname, join, normalize } from 'node:path'

const root = new URL('../src/', import.meta.url).pathname
const port = Number(process.env.PORT || 4321)
const types = {
  '.css': 'text/css; charset=utf-8',
  '.html': 'text/html; charset=utf-8',
  '.js': 'text/javascript; charset=utf-8',
  '.png': 'image/png',
  '.svg': 'image/svg+xml',
}

createServer(async (req, res) => {
  const urlPath = decodeURIComponent(new URL(req.url, 'http://localhost').pathname)
  const safe = normalize(urlPath).replace(/^(\.\.(\/|\\|$))+/, '')
  let file = join(root, safe === '/' ? 'index.html' : safe)
  try {
    const info = await stat(file)
    if (info.isDirectory())
      file = join(file, 'index.html')
  }
  catch {
    res.writeHead(404, { 'content-type': 'text/plain; charset=utf-8' })
    res.end('Not found')
    return
  }
  res.writeHead(200, {
    'cache-control': 'no-store',
    'content-type': types[extname(file)] || 'application/octet-stream',
  })
  createReadStream(file).pipe(res)
}).listen(port, () => {
  console.log(`oo site: http://localhost:${port}`)
})
