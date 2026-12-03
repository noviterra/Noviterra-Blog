import { fileURLToPath, URL } from 'node:url'
import { defineConfig, loadEnv } from 'vite'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

export default defineConfig(({ mode }) => {
  const env = loadEnv(mode, process.cwd(), '')
  return {
    plugins: [vue(), tailwindcss()],
    resolve: { alias: { '@': fileURLToPath(new URL('./src', import.meta.url)) } },
    server: {
      port: 5173,
      strictPort: true,
      // Development-only routing to existing services. No backend changes required.
      proxy: {
        '/api/article': {
          target: env.ARTICLE_PROXY_TARGET || 'http://127.0.0.1:8004',
          changeOrigin: true,
          rewrite: (p) => p.replace(/^\/api\/article/, '/novblog/article'),
        },
        '/api/notice': {
          target: env.NOTICE_PROXY_TARGET || 'http://127.0.0.1:8002',
          changeOrigin: true,
          rewrite: (p) => p.replace(/^\/api\/notice/, '/novblog/notice'),
        },
        ...(env.MEDIA_PROXY_TARGET
          ? {
              '/media': {
                target: env.MEDIA_PROXY_TARGET,
                changeOrigin: true,
                rewrite: (p: string) => p.replace(/^\/media/, '/static/articlecover'),
              },
            }
          : {}),
      },
    },
    build: { target: 'es2022', sourcemap: false, chunkSizeWarningLimit: 500 },
  }
})
