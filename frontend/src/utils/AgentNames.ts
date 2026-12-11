// Agent names are their files' names, and a disk that ignores case holds one file for names that differ only in case, so names are compared without it.
const sameName = (one: string, other: string) => one.toLowerCase() === other.toLowerCase()

export const isAgentNameTaken = (taken: string[], name: string) => taken.some((one) => sameName(one, name))

export function untitledAgentName(taken: string[]): string {
  let name = 'Untitled'
  for (let n = 2; isAgentNameTaken(taken, name); n++) name = `Untitled ${n}`
  return name
}
