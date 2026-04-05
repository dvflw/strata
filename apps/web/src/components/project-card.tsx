import { Link } from '@tanstack/react-router'
import type { Project } from '~/lib/api'

type Props = {
  project: Project
}

export function ProjectCard({ project }: Props) {
  return (
    <Link
      to="/projects/$projectId"
      params={{ projectId: project.id }}
      className="block rounded-sm border bg-card p-4 shadow-sm transition-colors hover:bg-accent"
    >
      <h3 className="font-semibold">{project.name}</h3>
      <p className="mt-1 text-sm text-muted-foreground">
        Created {new Date(project.created_at).toLocaleDateString()}
      </p>
    </Link>
  )
}
