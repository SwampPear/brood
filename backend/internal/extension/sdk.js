// brood's extension SDK, imported from /extensions.js by a page in a brood tab. Every call is a message to the brood page around this one, which answers it with brood's own features once the person has granted the permission the call needs.

let lastId = 0
const waiting = new Map()
const treeHandlers = new Set()
const fileHandlers = new Set()
let unheardFileChange = null
let subscribedToTree = null

window.addEventListener('message', (event) => {
  const message = event.data
  if (event.source !== window.parent || message?.brood !== 1) return
  if (message.event === 'tree') return treeHandlers.forEach((handler) => handler(message.payload))
  if (message.event === 'file') {
    if (fileHandlers.size === 0) unheardFileChange = message.payload
    return fileHandlers.forEach((handler) => handler(message.payload))
  }
  const answer = waiting.get(message.id)
  if (!answer || !('result' in message || 'error' in message)) return
  waiting.delete(message.id)
  if ('error' in message) answer.reject(new Error(message.error))
  else answer.resolve(message.result)
})

function call(method, ...params) {
  if (window.parent === window) return Promise.reject(new Error('This page is not in a brood tab, so it has no brood to call.'))
  const id = ++lastId
  return new Promise((resolve, reject) => {
    waiting.set(id, { resolve, reject })
    window.parent.postMessage({ brood: 1, id, method, params }, '*')
  })
}

export const brood = {
  context: () => call('context'),
  docs: {
    list: () => call('docs.list'),
    read: (root, path) => call('docs.read', root, path),
    write: (root, path, text) => call('docs.write', root, path, text),
  },
  file: {
    read: () => call('file.read'),
    write: (text) => call('file.write', text),
    imageUrl: (link) => call('file.imageUrl', link),
    // A change that came before any page listened is handed to the first that does, or the page would write its stale text over it.
    async onChange(handler) {
      fileHandlers.add(handler)
      if (unheardFileChange) handler(unheardFileChange)
      unheardFileChange = null
      return () => {
        fileHandlers.delete(handler)
      }
    },
  },
  settings: {
    read: () => call('settings.read'),
  },
  decide: (decision) => call('decide', decision),
  generate: (generation) => call('generate', generation),
  tabs: {
    openDoc: (root, path) => call('tabs.openDoc', root, path),
  },
  events: {
    async on(type, handler) {
      if (type !== 'tree') throw new Error(`brood sends "tree" events only, not ${JSON.stringify(type)}.`)
      subscribedToTree ??= call('events.subscribe', 'tree').catch((error) => {
        subscribedToTree = null
        throw error
      })
      await subscribedToTree
      treeHandlers.add(handler)
      return () => {
        treeHandlers.delete(handler)
      }
    },
  },
}
