// Automation names are their files' names, and a disk that ignores case holds one file for names that differ only in case, so names are compared without it.
const sameName = (one: string, other: string) => one.toLowerCase() === other.toLowerCase()

export const isAutomationNameTaken = (taken: string[], name: string) => taken.some((one) => sameName(one, name))

export function untitledAutomationName(taken: string[]): string {
  let name = 'Untitled'
  for (let n = 2; isAutomationNameTaken(taken, name); n++) name = `Untitled ${n}`
  return name
}
