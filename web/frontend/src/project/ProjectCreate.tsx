import { type SubmitEvent, type MouseEvent, Suspense } from "react";
import { useForm } from "@tanstack/react-form";
import * as common from "@/common";
import { useNavigate } from "react-router";
import projectService from "@/service/project.service";
import { VisibilityFormToggle } from "@/components/Visibility";
import { FormInputError } from "@/components/Error";
import {
    ProjectPermissionOwner,
    VisibilityPrivate,
    type Visibility,
} from "@/types";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Loading, StandardError } from "@/components";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { AppError } from "@/errors";
import { toast } from "sonner";

export default function () {
    return (
        <div className="flex flex-col gap-2">
            <h1 className="title text-xl px-4 pt-4">Create project</h1>
            <ErrorBoundary FallbackComponent={Error}>
                <Suspense fallback={<Loading />}>
                    <ProjectCreate />
                </Suspense>
            </ErrorBoundary>
        </div>
    );
}

function Error({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            title="Could not load projects"
            error={error as Error}
            resetErrorBoundary={resetErrorBoundary}
        />
    );
}

function useFormProjectCreate() {
    const navigate = useNavigate();
    const queryClient = useQueryClient();

    return useForm({
        defaultValues: {
            label: "",
            description: "",
            visibility: VisibilityPrivate as Visibility,
        },
        onSubmit: async ({ value, createErrorMap }) => {
            const project = {
                Label: value.label.trim(),
                Description: value.description.trim(),
                Visibility: value.visibility,
            };

            return await projectService
                .projectCreate(project)
                .then((projectId) => {
                    queryClient.invalidateQueries({
                        queryKey: [common.QUERY_KEY_USER_PROJECTS],
                    });

                    toast.success("Project created");
                    navigate(`/project/${projectId}`);
                })
                .catch((err: AppError) => {
                    return createErrorMap({
                        form: err instanceof Error ? err.message : String(err),
                    });
                });
        },
    });
}

function ProjectCreate() {
    const navigate = useNavigate();
    const { data: projects } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_USER_PROJECTS],
        queryFn: projectService.userProjects,
    });
    const form = useFormProjectCreate();

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    async function onSubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    const userProjectLabels = projects
        .filter((project) => {
            return project.Permissions.includes(ProjectPermissionOwner);
        })
        .map((project) => project.Project.Label);
    return (
        <form
            id="create-project-form"
            onSubmit={onSubmit}
            className="flex flex-col gap-4 px-4"
        >
            <form.Subscribe selector={(state) => state.errors}>
                {(errors) => <FormInputError errors={errors} />}
            </form.Subscribe>
            <div className="flex flex-col gap-4">
                <form.Field
                    name="label"
                    validators={[
                        {
                            triggers: ["change"],
                            run: ({ value }) => {
                                const label = value.trim();
                                if (label.length === 0) {
                                    return "Label can not be empty";
                                }
                                if (userProjectLabels.includes(label)) {
                                    return "You alredy have a project with this label";
                                }
                                return undefined;
                            },
                        },
                    ]}
                >
                    {(field) => (
                        <div>
                            <label>
                                <span className="block font-semibold pb-1">
                                    Name
                                </span>
                                <input
                                    type="text"
                                    id="label"
                                    name="label"
                                    placeholder="Name"
                                    className="input-basic"
                                    value={field.value}
                                    onChange={(e) =>
                                        field.handleChange(
                                            e.target.value.trimStart(),
                                        )
                                    }
                                    aria-invalid={field.errors.length > 0}
                                    required
                                />
                            </label>
                            <FormInputError
                                errors={field.errors}
                                className="pt-1"
                            />
                        </div>
                    )}
                </form.Field>
                <div>
                    <form.Field name="visibility">
                        {(field) => (
                            <VisibilityFormToggle
                                value={field.value}
                                onChange={field.handleChange}
                            />
                        )}
                    </form.Field>
                </div>
                <div>
                    <form.Field name="description">
                        {(field) => (
                            <label>
                                <span className="block font-semibold pb-1">
                                    Description
                                </span>
                                <textarea
                                    name="description"
                                    placeholder="Description"
                                    className="input-basic w-full max-w-100"
                                    value={field.value}
                                    onChange={(e) =>
                                        field.handleChange(
                                            e.target.value.trimStart(),
                                        )
                                    }
                                />
                            </label>
                        )}
                    </form.Field>
                </div>
            </div>
            <div className="flex gap-4">
                <form.Subscribe
                    selector={(state) =>
                        [state.canSubmit, state.isSubmitting] as const
                    }
                >
                    {([canSubmit, isSubmitting]) => (
                        <>
                            <button
                                type="button"
                                id="cancel"
                                className="btn-cancel"
                                disabled={isSubmitting}
                                onMouseDown={cancel}
                            >
                                Cancel
                            </button>
                            <button
                                type="submit"
                                id="submit"
                                className="btn-submit"
                                disabled={!canSubmit || isSubmitting}
                            >
                                {isSubmitting ? "Creating" : "Create"}
                            </button>
                        </>
                    )}
                </form.Subscribe>
            </div>
        </form>
    );
}
