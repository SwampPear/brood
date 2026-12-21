'use client'

import { useJson } from '@/hooks/core/useJson'
import type { Extension } from '@/types/Extension'

export const useExtensions = () => useJson<Extension[]>('/api/extensions', ['resync'])
