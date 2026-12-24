import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';

// 開発中は /api/* を Go の API へ転送する。
// フロントからは相対パスで呼べるので、CORS に頼らずに済む。
const API_TARGET = 'http://localhost:8080';

export default defineConfig({
  plugins: [react()],
  server: {
    // Vite の既定の 5173 は、ほかのプロジェクトと同時に動かすとぶつかるので避ける。
    // 5174 が使えないときは、別のポートに切り替えずに起動を失敗させる
    port: 5174,
    strictPort: true,
    proxy: {
      '/api': {
        target: API_TARGET,
        changeOrigin: true,
        rewrite: (path) => path.replace(/^\/api/, ''),
      },
    },
  },
  // プレビューも開発サーバーと同じプロキシを使う（Vite の既定）。
  // API は GET 以外を ALLOWED_ORIGIN（http://localhost:5174）からしか受け付けないので、ポートもそろえる
  preview: {
    port: 5174,
    strictPort: true,
  },
});
