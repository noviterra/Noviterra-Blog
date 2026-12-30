import { fileURLToPath, URL } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiProxy = {
    '/api': { target: env.API_PROXY_TARGET || 'http://127.0.0.1:8000', changeOrigin: true },
  }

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
      // Development-only routing to the Gin API. Production should use an HTTPS same-origin reverse proxy.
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
