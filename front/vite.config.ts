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
] as const

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  const apiProxy = Object.fromEntries(
    apiServices.map(([service, port]) => [
      `/api/${service}`,
      {
        target: env[`${service.toUpperCase()}_PROXY_TARGET`] || `http://127.0.0.1:${port}`,
        changeOrigin: true,
        rewrite: (path: string) => path.replace(new RegExp(`^/api/${service}`), `/novblog/${service}`),
      },
    ]),
  )

  return {
    plugins: [vue(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5173,
      strictPort: true,
      // Development-only routing to existing Go services. Production should use an HTTPS same-origin reverse proxy.
      proxy: {
        ...apiProxy,
        '/media/useravatar': {
          target: env.USER_AVATAR_PROXY_TARGET || env.USER_PROXY_TARGET || 'http://127.0.0.1:8003',
          changeOrigin: true,
          rewrite: (path: string) => path.replace(/^\/media\/useravatar/, '/static/useravatar'),
        },
        ...(env.MEDIA_PROXY_TARGET
          ? {
              '/media': {
                target: env.MEDIA_PROXY_TARGET,
                changeOrigin: true,
                rewrite: (path: string) => path.replace(/^\/media/, '/static/articlecover'),
              },
            }
          : {}),
      },
    },
    build: { target: 'es2022', sourcemap: false, chunkSizeWarningLimit: 500 },
  }
})
