/// <reference types="vitest/config" />
import react from '@vitejs/plugin-react'
import { defineConfig } from 'vite'

export default defineConfig({
  plugins: [react()],
  test: {
    environment: 'jsdom',
    setupFiles: ['./src/test/setup.ts'],
    coverage: {
      provider: 'v8',
      include: ['src/**/*.{ts,tsx}'],
      // lcov paths are written relative to the repository root, where SonarQube runs
      reporter: ['text', ['lcovonly', { projectRoot: '..' }]],
    },
  },
})
