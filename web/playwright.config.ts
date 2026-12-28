import path from 'node:path'
import { fileURLToPath } from 'node:url'
import { defineConfig } from '@playwright/test'

const directorio = path.dirname(fileURLToPath(import.meta.url))
const baseURL = process.env.PLAYWRIGHT_BASE_URL
const binario =
  process.env.PLAYWRIGHT_BIN ??
  path.resolve(directorio, '../build/sin-rencores')
const outputDir =
  process.env.PLAYWRIGHT_OUTPUT_DIR ??
  path.resolve(directorio, '../build/playwright')

export default defineConfig({
  testDir: './e2e',
  outputDir,
  fullyParallel: true,
  timeout: 30_000,
  expect: {
    timeout: 5_000,
  },
  reporter: [['list']],
  use: {
    baseURL: baseURL ?? 'http://127.0.0.1:4173',
  },
  webServer: baseURL
    ? undefined
    : {
        command: `"${binario}" -addr 127.0.0.1:4173`,
        url: 'http://127.0.0.1:4173/healthz',
        reuseExistingServer: false,
        timeout: 15_000,
      },
})
