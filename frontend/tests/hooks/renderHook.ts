import type { DependencyList, EffectCallback } from 'react'

// The tests run in node with no DOM to mount into, so a test that needs a hook's state across renders mocks react's own hooks with these:
// vi.mock('react', async (original) => ({ ...(await original()), ...(await import('<path>/renderHook')).fakeHooks }))

class Effect {
  constructor(
    public deps: DependencyList | undefined,
    public cleanup: ReturnType<EffectCallback>,
  ) {}
}

let slots: unknown[] = []
let cursor = 0
let stateChanged = false
let effectsDue: (() => void)[] = []

const changed = (a: DependencyList | undefined, b: DependencyList | undefined) => !a || !b || a.some((dep, index) => !Object.is(dep, b[index]))

export const fakeHooks = {
  useState<Value>(initial: Value | (() => Value)) {
    const slot = cursor++
    if (!(slot in slots)) slots[slot] = initial instanceof Function ? initial() : initial
    const set = (next: Value | ((current: Value) => Value)) => {
      slots[slot] = next instanceof Function ? next(slots[slot] as Value) : next
      stateChanged = true
    }
    return [slots[slot] as Value, set] as const
  },
  useRef<Value>(initial: Value) {
    const slot = cursor++
    if (!(slot in slots)) slots[slot] = { current: initial }
    return slots[slot] as { current: Value }
  },
  useEffect(effect: EffectCallback, deps?: DependencyList) {
    const slot = cursor++
    const previous = slots[slot] as Effect | undefined
    if (previous && !changed(deps, previous.deps)) return
    effectsDue.push(() => {
      previous?.cleanup?.()
      slots[slot] = new Effect(deps, effect())
    })
  },
}

// Renders again while an effect changes state, as React would.
export function renderHook<Result>(hook: () => Result) {
  slots = []
  let result: Result
  const render = () => {
    for (let pass = 0; pass < 10; pass++) {
      cursor = 0
      stateChanged = false
      effectsDue = []
      result = hook()
      effectsDue.forEach((run) => run())
      if (!stateChanged) return
    }
    throw new Error('The hook kept changing its state.')
  }
  render()
  return {
    get result() {
      return result
    },
    rerender: render,
    unmount: () => slots.forEach((slot) => slot instanceof Effect && slot.cleanup?.()),
  }
}
