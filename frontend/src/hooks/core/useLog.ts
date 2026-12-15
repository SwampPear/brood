'use client'

import { useSyncExternalStore } from 'react'
import { readLog, subscribeLog } from '@/utils/core/Log'

const NONE: never[] = []

export const useLog = () => useSyncExternalStore(subscribeLog, readLog, () => NONE)
