import { useEffect, useRef } from "react";
import type { Project } from "@/shared/types/project";

/** Opens the saved project a link names (?open=<id>), as `nexusql ./app.db` prints it. */
export function useOpenFromLink(
  id: string | null,
  projects: Project[] | undefined,
  open: (req: { projectId: string; name: string }) => void,
) {
  const done = useRef(false);
  const project = id ? projects?.find((p) => p.id === id) : undefined;

  useEffect(() => {
    if (!project || done.current) return;
    done.current = true;
    open({ projectId: project.id, name: project.name });
  }, [project, open]);
}
