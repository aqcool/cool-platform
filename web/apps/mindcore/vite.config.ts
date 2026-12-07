import { dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createAppViteConfig } from '@cool/shared/vite/createAppViteConfig';

export default createAppViteConfig({
  appDir: dirname(fileURLToPath(import.meta.url)),
  extraManualChunks(id: string) {
    if (id.includes('@tiptap/')) return 'vendor-tiptap';
    if (id.includes('/node_modules/d3') || id.includes('/d3-')) return 'vendor-d3';
    if (id.includes('/node_modules/ai/') || id.includes('/node_modules/ai@')) return 'vendor-ai';
    if (id.includes('codemirror') || id.includes('@codemirror/')) return 'vendor-codemirror';
    if (id.includes('/shiki/') || id.includes('@shikijs/')) return 'vendor-shiki';
    if (id.includes('@vue-flow/')) return 'vendor-vue-flow';
  },
});
