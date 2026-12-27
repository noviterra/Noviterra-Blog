import { fileURLToPath, URL } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

const apiServices = [
  ['identity', 8001],
  ['notice', 8002],
  ['user', 8003],
  ['article', 8004],
  ['comment', 8005],
  ['site', 8006],
  ['agent', 8007],
  ['file', 8008],
] as const

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiProxy = Object.fromEntries(
    apiServices.map(([service, port]) => [
      `/api/${service}`,
      {
        target:
          env[`${service.toUpperCase()}_PROXY_TARGET`] || env.API_PROXY_TARGET || `http://127.0.0.1:${port}`,
        changeOrigin: true,
        rewrite: (path: string) => path.replace(new RegExp(`^/api/${service}`), `/novblog/${service}`),
      },
    ]),
  )

  // Static media is served by the site nginx container, so development reuses the production
  // locations: /media/useravatar/ -> static/useravatar/, /media/ -> static/articlecover/,
  // /static/ -> the whole static tree (article content images and friend-link logos).
  const staticTarget = env.NGINX_PROXY_TARGET || 'http://127.0.0.1:8080'
  const staticProxy = Object.fromEntries(
    ['/media', '/static'].map((context) => [context, { target: staticTarget, changeOrigin: true }]),
  )

  return {
    plugins: [vue(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5173,
      strictPort: true,
      // Development-only routing to existing Go services. Production should use an HTTPS same-origin reverse proxy.
      proxy: { ...apiProxy, ...staticProxy },
    },
    build: {
      target: 'es2022',
      sourcemap: false,
      chunkSizeWarningLimit: 500,
      rolldownOptions: { input: ['index.html', 'jump.html'] },
      assetsInlineLimit: (path) => (path.endsWith('.woff2') ? false : undefined),
    },
  }
})
