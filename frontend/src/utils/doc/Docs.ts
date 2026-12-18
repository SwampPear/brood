import { apiUrl, deleteJson, getJson, postJson, putJson } from '@/utils/core/Api'

const placeQuery = (root: string, path: string) => new URLSearchParams({ root, path }).toString()

export const readDoc = (root: string, path: string) => getJson<{ text: string }>(`/api/doc?${placeQuery(root, path)}`).then((answer) => answer.text)

// keepalive lets a save started as the page closes still go out.
export const writeDoc = (root: string, path: string, text: string, keepalive = false) =>
  putJson<null>('/api/doc', { root, path, text }, keepalive).then(() => undefined)

export const createDoc = (root: string, path: string, text: string) => postJson<null>('/api/doc', { root, path, text })

export const createFolder = (root: string, path: string) => postJson<null>('/api/doc/folder', { root, path })

export const deleteFolder = (root: string, path: string) => deleteJson<null>(`/api/doc/folder?${placeQuery(root, path)}`)

export const moveDoc = (root: string, from: string, to: string) => putJson<null>('/api/doc/move', { root, from, to })

export const deleteDoc = (root: string, path: string) => deleteJson<null>(`/api/doc?${placeQuery(root, path)}`)

export const docImageUrl = (root: string, path: string) => apiUrl(`/api/doc/image?${placeQuery(root, path)}`)
