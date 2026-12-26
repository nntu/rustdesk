import { defineConfig } from 'vite'
import * as path from 'path'
import * as dotenv from 'dotenv'
import * as fs from 'fs'
import vue from '@vitejs/plugin-vue'
import tailwindcss from '@tailwindcss/vite'

const NODE_ENV = process.env.NODE_ENV || 'development'
const envFile = `.env.${NODE_ENV}`
const envConfig = dotenv.parse(fs.readFileSync(envFile))
for (const k in envConfig) {
  process.env[k] = envConfig[k]
}

let alias = {
  '@': path.resolve(import.meta.dirname, './src'),
  'vue$': 'vue/dist/vue.runtime.esm-bundler.js',
}

const conf = {
  base: './', // The location of the index.html file
  root: './', // Resource path imported by js, src
  server: {
    open: true,
    port: process.env.VITE_DEV_PORT,
    proxy: {
      [process.env.VITE_SERVER_API]: {
        target: process.env.VITE_SERVER_PATH,
        // rewrite: path => path.replace(/^\/api/, '/api'), //For simulation
        changeOrigin: true,
      },
    },
  },
  build: {
    target: 'es2020',
    minify: 'esbuild', // Whether to compress, boolean | 'terser' | 'esbuild', esbuild is used by default
    manifest: false, // Whether to output maifest.json
    sourcemap: false, // Whether to output soucemap.json
    emptyOutDir: true,
    outDir: 'dist', // output directory
    chunkSizeWarningLimit: 1100,
    rollupOptions: {
      output: {
        manualChunks (id) {
          const nmIdx = id.lastIndexOf('node_modules/')
          if (nmIdx !== -1) {
            const pkgPath = id.slice(nmIdx + 'node_modules/'.length)
            const pkgName = pkgPath.split('/')[0]
            switch (pkgName) {
              case '@popperjs':
              case '@vue':
              case 'vue':
              case 'vue-router':
              case 'pinia':
                return '_vue-core'
              case '@element-plus':
                return '_ep-icons'
              case 'axios':
              case 'protobufjs':
              case 'marked':
              case 'lodash-es':
              case 'sweetalert2':
              case 'element-plus':
                return '_' + pkgName
              default:
                return '__vendor'
            }
          }
        },
        chunkFileNames: 'static/chunk/[name]-[hash].js',
        entryFileNames: 'static/entry/[name]-[hash].js',
        assetFileNames: 'static/[ext]/[name]-[hash].[ext]'
      },
    },
  },
  css: {
    preprocessorOptions: {
      scss: {
        javascriptEnabled: true,
      },
    },
  },
  resolve: {
    alias,
  },
  plugins: [
    tailwindcss(),
    vue(),
  ],
}

// https://vitejs.dev/config/
export default defineConfig(conf)
