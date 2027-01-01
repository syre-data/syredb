import { QUERY_KEY_PROJECT_RESOURCES } from "@/common";
import { Loading, StandardError } from "@/components";
import projectService from "@/service/project.service";
import { useSuspenseQuery } from "@tanstack/react-query";
import { Suspense, type ComponentProps } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { redirect, useParams } from "react-router";
import type { UUIDTypes } from "uuid";

export default function () {
    const { project_id: projectId } = useParams();
    if (!projectId) {
        console.error("project id not present");
        redirect("/");
        return;
    }

    return (
        <ErrorBoundary FallbackComponent={ProjectDataInsertError}>
            <Suspense fallback={<Loading />}>
                <ProjectDataInsert projectId={projectId} />
            </Suspense>
        </ErrorBoundary>
    );
}

function ProjectDataInsertError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load project"}
        />
    );
}

interface ProjectDataInsertProps extends ComponentProps<"main"> {
    projectId: UUIDTypes;
}
function ProjectDataInsert({ projectId }: ProjectDataInsertProps) {
    const { data: resources } = useSuspenseQuery({
        queryKey: [QUERY_KEY_PROJECT_RESOURCES, projectId],
        queryFn: async () => await projectService.projectResources(projectId),
    });

    return (
        <main>
            <div className="py-2">
                <h1 className="px-4 title tezt-xl">
                    Add data to {resources.Project.Label}
                </h1>
            </div>
            <div>Data table</div>
        </main>
    );
}
