// brood's extension SDK, imported from /extensions.js by a page in a brood tab. Every call is a message to the brood page around this one, which answers it.

let lastId = 0
const waiting = new Map()
const handlers = { file: new Set(), theme: new Set() }
let unheardFileChange = null

window.addEventListener('message', ({ source, data: message }) => {
  if (source !== window.parent || message?.brood !== 1) return
  if (message.event in handlers) {
    if (message.event === 'file' && handlers.file.size === 0) unheardFileChange = message.payload
    return handlers[message.event].forEach((handler) => handler(message.payload))
  }
  const answer = waiting.get(message.id)
  if (!answer) return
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

function on(event, handler) {
  handlers[event].add(handler)
  return () => void handlers[event].delete(handler)
}

export const brood = {
  context: () => call('context'),
  onTheme: (handler) => on('theme', handler),
  settings: { read: () => call('settings.read') },
  decide: (decision) => call('decide', decision),
  generate: (generation) => call('generate', generation),
  file: {
    read: () => call('file.read'),
    write: (text) => call('file.write', text),
    // A change that came before any page listened is handed to the first that does, or the page would write its stale text over it.
    onChange(handler) {
      const stop = on('file', handler)
      if (unheardFileChange) handler(unheardFileChange)
      unheardFileChange = null
      return stop
    },
  },
}
