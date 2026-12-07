import { defineConfig } from 'vite'
import react from '@vitejs/plugin-react'

// The Tiltfile passes PORT and GATEWAY_URL from ports.json. The defaults let
// `npm run dev` work on its own.
const port = Number(process.env.PORT || 5173)
const gateway = process.env.GATEWAY_URL || 'http://127.0.0.1:8080'

// Answers /healthz like the Go services, so Tilt's readiness probe can check
// that this port is really served by the web UI.
const healthz = {
  name: 'healthz',
  configureServer(server) {
    server.middlewares.use('/healthz', (_req, res) => {
      res.setHeader('Content-Type', 'application/json')
      res.end(JSON.stringify({ service: 'web', status: 'ok' }))
    })
  },
}

export default defineConfig({
  plugins: [react(), healthz],
  server: {
    host: '127.0.0.1', // loopback only, like the Go services
    port,
    strictPort: true, // fail on a port clash instead of picking another port
    proxy: {
      // /api/orders/1001 -> gateway /orders/1001, so the browser never needs CORS.
      '/api': { target: gateway, rewrite: (p) => p.replace(/^\/api/, '') },
    },
  },
})
