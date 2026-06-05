import { defineConfig } from 'vite';
import react from '@vitejs/plugin-react';
import path from 'path';

export default defineConfig({
  plugins: [react()],
  resolve: {
    alias: {
      '@': path.resolve(__dirname, './src'),
    },
  },
  server: {
    port: 5173,
    proxy: {
      '/api': {
        target: 'http://localhost:47891',
        changeOrigin: true,
      },
      '/ws': {
        target: 'ws://localhost:47891',
        ws: true,
      },
    },
  },
});
