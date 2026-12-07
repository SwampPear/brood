import type { Project } from '@/types/Project'
import { treeOf } from './Tree'

export const DUMMY_PROJECTS: Project[] = [
  {
    name: 'handbook',
    repos: {
      handbook: treeOf([
        'README.md',
        'Roadmap.md',
        'goals/2026.md',
        'goals/Q1.md',
        'notes/meetings/kickoff.md',
        'notes/meetings/retro.md',
        'notes/ideas.md',
        'assets/diagram.png',
        'drafts/',
      ]),
      api: treeOf(['README.md', 'go.mod', 'cmd/server/main.go', 'internal/api/server.go', 'internal/api/routes.go', 'tests/api/health_test.go']),
      site: treeOf(['README.md', 'package.json', 'src/app/layout.tsx', 'src/app/page.tsx', 'public/logo.svg']),
    },
  },
  {
    name: 'research',
    repos: { research: treeOf(['README.md', 'papers/attention.md', 'papers/diffusion.md', 'reading-list.md']) },
  },
  {
    name: 'personal',
    repos: { personal: treeOf(['journal/2026-12-07.md', 'recipes/bread.md', 'todo.md']) },
  },
]
