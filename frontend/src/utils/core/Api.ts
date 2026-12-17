import { messageOf } from '@/utils/core/Errors'
import { logError } from '@/utils/core/Log'

const base = process.env.NEXT_PUBLIC_API_URL

// An empty base is a site the daemon serves itself, so its routes are on the page's own origin.
export function apiUrl(path: string): string {
  if (base === undefined) throw new Error('NEXT_PUBLIC_API_URL is not set: run brood through its cli')
  return `${base || window.location.origin}${path}`
}

async function request<Answer>(method: string, path: string, body?: unknown, keepalive = false): Promise<Answer> {
  const response = await fetch(apiUrl(path), {
    method,
    headers: body === undefined ? undefined : { 'content-type': 'application/json' },
    body: body === undefined ? undefined : JSON.stringify(body),
    keepalive,
  }).catch((error) => {
    logError(`${method} ${path}: ${messageOf(error)}`)
    throw error
  })
  const answer = await response.json().catch(() => null)
  if (!response.ok) {
    const message = answer?.error ?? `${method} ${path} answered ${response.status}`
    logError(message)
    throw new Error(message)
  }
  return answer as Answer
}

export const getJson = <Answer>(path: string) => request<Answer>('GET', path)

export const postJson = <Answer>(path: string, body: unknown) => request<Answer>('POST', path, body)

export const putJson = <Answer>(path: string, body: unknown, keepalive = false) => request<Answer>('PUT', path, body, keepalive)

export const deleteJson = <Answer>(path: string) => request<Answer>('DELETE', path)
