import react from '@vitejs/plugin-react';
import { defineConfig } from 'vite';

// In development the Go server runs on 8090 and Vite forwards the API to it.
export default defineConfig({
  plugins: [react()],
  server: { proxy: { '/api': 'http://127.0.0.1:8090' } },
});
