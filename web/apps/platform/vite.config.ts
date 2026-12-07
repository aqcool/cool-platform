import { dirname } from 'node:path';
import { fileURLToPath } from 'node:url';
import { createAppViteConfig } from '@cool/shared/vite/createAppViteConfig';

export default createAppViteConfig({
  appDir: dirname(fileURLToPath(import.meta.url)),
});
