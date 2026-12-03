import { spawn } from 'node:child_process'
import process from 'node:process'
import { fileURLToPath } from 'node:url'
import { preview } from 'vite'

// Own the server in-process so cleanup doesn't depend on a platform-specific shell tree kill.
const server = await preview({
  build: { outDir: 'dist-demo' },
  preview: { host: '127.0.0.1', port: 4178, strictPort: true },
})
try {
  const cli = fileURLToPath(import.meta.resolve('@playwright/test/cli'))
  process.exitCode = await new Promise((resolve, reject) => {
    const runner = spawn(process.execPath, [cli, 'test', ...process.argv.slice(2)], { stdio: 'inherit' })
    runner.once('error', reject)
    runner.once('exit', (code) => resolve(code ?? 1))
  })
} finally {
  await new Promise((resolve, reject) => {
    server.httpServer.close((error) => (error ? reject(error) : resolve()))
  })
}
