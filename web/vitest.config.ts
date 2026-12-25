import { defineConfig, mergeConfig } from 'vitest/config'

import viteConfig from './vite.config.ts'

export default mergeConfig(viteConfig, defineConfig({ test: { environment: 'jsdom', setupFiles: './src/__tests__/setup.ts', restoreMocks: true } }))
