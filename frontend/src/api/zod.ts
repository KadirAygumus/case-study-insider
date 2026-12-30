import { z } from 'zod'

// Zod would otherwise create code while the page runs, which nginx.conf forbids. This has
// to run before the first schema is made, so main.ts imports it first.
z.config({ jitless: true })
