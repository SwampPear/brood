'use client'

import { useState, type FormEvent } from 'react'
import { Button } from '@/components/core/Button'
import { Modal } from '@/components/core/Modal'
import type { ProjectSummary } from '@/types/Project'
import type { Refusal } from '@/types/Refusal'

interface ProjectPickerProps {
  projects: ProjectSummary[]
  activePath: string | null
  home: string
  onOpen: (path: string) => void
  onCreate: (name: string) => Refusal
  onClose: () => void
}

export function ProjectPicker({ projects, activePath, home, onOpen, onCreate, onClose }: ProjectPickerProps) {
  const [name, setName] = useState('')
  const [createRefusal, setCreateRefusal] = useState<Refusal>(null)
  const hasNoProjects = projects.length === 0

  const submit = (event: FormEvent) => {
    event.preventDefault()
    const refusal = onCreate(name.trim())
    if (refusal) return setCreateRefusal(refusal)
    onClose()
  }

  return (
    <Modal
      title={hasNoProjects ? 'New project' : 'Projects'}
      description={hasNoProjects ? `A project is where you work. It is a folder in ${home}.` : `Every folder in ${home} is a project.`}
      onClose={onClose}
      footer={
        <>
          <Button onClick={onClose}>Cancel</Button>
          <Button form="new-project" disabled={!name.trim()}>
            Create Project
          </Button>
        </>
      }
    >
      <div className="flex flex-col gap-4">
        {!hasNoProjects && (
          <ul className="m-0 flex list-none flex-col gap-px p-0">
            {projects.map((project) => (
              <li key={project.path}>
                <button
                  type="button"
                  className="flex w-full cursor-pointer items-baseline gap-3 rounded-sm px-2 py-1.5 text-left hover:bg-ink/6 aria-current:bg-ink/10"
                  aria-current={project.path === activePath}
                  onClick={() => {
                    if (project.path !== activePath) onOpen(project.path)
                    onClose()
                  }}
                >
                  <span className="font-semibold">{project.name}</span>
                  <span className="truncate text-xs text-ink-faint">{project.path}</span>
                </button>
              </li>
            ))}
          </ul>
        )}

        <form id="new-project" className="flex flex-col gap-2" onSubmit={submit}>
          {!hasNoProjects && <h2 className="m-0 font-display text-sm tracking-tight">New project</h2>}
          <label className="flex flex-col gap-1 text-xs text-ink-faint">
            Name
            <input
              className="rounded-sm border border-ink/10 bg-ink/4 px-2 py-1.5 text-sm text-ink outline-none focus:border-ink/25"
              value={name}
              onChange={(event) => {
                setName(event.target.value)
                setCreateRefusal(null)
              }}
              placeholder="handbook"
              required
            />
          </label>
          {createRefusal && (
            <p className="m-0 text-xs text-danger" role="alert">
              {createRefusal}
            </p>
          )}
        </form>
      </div>
    </Modal>
  )
}
