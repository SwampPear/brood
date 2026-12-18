import type { MenuAction, MenuBranch, MenuEntry, MenuSection } from '@/types/Menu'

// A run of entries, with the ones switched off by `false` left out.
export const section = (...actions: (MenuEntry | false)[]): MenuSection => ({ actions: actions.filter((action) => action !== false) })

// Sections in order, with the empty ones left out.
export const menuOf = (...sections: MenuSection[]): MenuSection[] => sections.filter((one) => one.actions.length > 0)

// A menu of agents or automations by name, each folder of their path a submenu of its own, its folders before its names.
export function namedMenuOf(names: string[], chosen: string | null, onChoose: (name: string) => void): MenuSection[] {
  const sectionAt = (folder: string, under: string[]): MenuSection => {
    const inside = under.map((name) => name.slice(folder.length))
    const folders = [...new Set(inside.filter((rest) => rest.includes('/')).map((rest) => rest.slice(0, rest.indexOf('/'))))]
    const branches: MenuBranch[] = folders.map((name) => ({
      id: `${folder}${name}/`,
      label: name,
      icon: 'folder-open',
      sections: [
        sectionAt(
          `${folder}${name}/`,
          under.filter((one) => one.startsWith(`${folder}${name}/`)),
        ),
      ],
    }))
    const named: MenuAction[] = under
      .filter((name) => !name.slice(folder.length).includes('/'))
      .map((name) => ({ id: name, label: name.slice(folder.length), selected: name === chosen, onSelect: () => onChoose(name) }))
    return { actions: [...branches, ...named] }
  }
  return [sectionAt('', names)]
}
