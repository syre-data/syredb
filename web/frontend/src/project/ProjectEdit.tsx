import { useParams, redirect, useNavigate } from "react-router";
import { ErrorBoundary } from "react-error-boundary";
import type { FallbackProps } from "react-error-boundary";
import {
    Suspense,
    useState,
    type ComponentProps,
    type MouseEvent,
    type SubmitEvent,
} from "react";
import { StandardError } from "@/components/Error";
import Icon from "@/icon";
import { useForm } from "@tanstack/react-form";
import projectService from "@/service/project.service";
import { useSuspenseQuery } from "@tanstack/react-query";
import {
    hasProjectPermission,
    MouseButton,
    QUERY_KEY_DB_PERMISSIONS,
    QUERY_KEY_PROJECT_PERMISSIONS,
    QUERY_KEY_PROJECT_USER_PERMISSIONS,
    QUERY_KEY_PROJECT_WITH_USER_PERMISSIONS,
    uuidToString,
} from "@/common";
import {
    ProjectPermissionDataCreate,
    ProjectPermissionDataGroupCreate,
    ProjectPermissionModify,
    ProjectPermissionOwner,
    ProjectPermissionRead,
    type Project,
    type ProjectPermission,
    type ProjectPermissionRx,
    type ProjectUserPermissionsUpdateDirectives,
    type User,
} from "@/types";
import { toast } from "sonner";
import { VisibilityFormToggle } from "@/components/Visibility";
import type { UUIDTypes } from "uuid";
import classNames from "classnames";
import { default as UserSearchComponent } from "@/components/UserSearch";
import appService from "@/service/app.service";

export default function () {
    const { project_id } = useParams();
    if (project_id) {
        return (
            <ErrorBoundary FallbackComponent={ProjectEditError}>
                <Suspense fallback={<Loading />}>
                    <ProjectEdit id={project_id} />
                </Suspense>
            </ErrorBoundary>
        );
    } else {
        throw redirect("/");
    }
}

function Loading() {
    return <div className="text-center pt-4">Loading</div>;
}

function ProjectEditError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load project"}
        />
    );
}

interface ProjectSettngsProps {
    id: string;
}
function ProjectEdit({ id }: ProjectSettngsProps) {
    const navigate = useNavigate();
    const {
        data: { Project: project, Permissions: userPermissions },
    } = useSuspenseQuery({
        queryKey: [QUERY_KEY_PROJECT_WITH_USER_PERMISSIONS, id],
        queryFn: async () => await projectService.projectWithUserPermission(id),
    });
    const {
        data: { Permissions: projectPermissions, Users: users },
    } = useSuspenseQuery({
        queryKey: [QUERY_KEY_PROJECT_USER_PERMISSIONS, id],
        queryFn: async () => await projectService.projectUserPermissions(id),
    });
    if (!hasProjectPermission(ProjectPermissionModify, userPermissions)) {
        toast.warning("You do not have permission to modify the project");
        navigate(-1);
    }

    return (
        <div>
            <Header projectLabel={project.Label} className="pt-2" />
            <ProjectEditForm project={project} className="pt-8 px-4" />
            <ProjectPermissions
                project={project.Id}
                permissions={projectPermissions}
                users={users}
                className="px-8"
            />
        </div>
    );
}

interface HeaderProps extends ComponentProps<"div"> {
    projectLabel: string;
}
function Header({ projectLabel, className, ...props }: HeaderProps) {
    const navigate = useNavigate();

    return (
        <div
            className={`px-4 flex justify-between gap-4 ${className}`}
            {...props}
        >
            <h1 className="title">Edit project</h1>
            <div>
                <button
                    type="button"
                    className="btn-cmd"
                    onMouseDown={() => navigate(-1)}
                >
                    <Icon.Close />
                </button>
            </div>
        </div>
    );
}

function useFormProjectEdit(project: Project) {
    return useForm({
        defaultValues: {
            label: project.Label,
            description: project.Description,
            visibility: project.Visibility,
        },
        onSubmit: async ({ value, formApi }) => {
            if (formApi.state.isPristine) {
                return;
            }

            const update = {
                Label: value.label.trim(),
                Description: value.description.trim(),
                Visibility: value.visibility,
            };

            await projectService
                .projectUpdate(project.Id, update)
                .then(() => {
                    formApi.reset(value);
                    toast.success("Project updated");
                })
                .catch((err) => {
                    toast.error(err);
                });
        },
    });
}

interface ProjectEditFormProps extends ComponentProps<"form"> {
    project: Project;
}
function ProjectEditForm({ project, ...props }: ProjectEditFormProps) {
    const form = useFormProjectEdit(project);
    function submit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        form.handleSubmit();
    }

    return (
        <form onSubmit={submit} {...props}>
            <div className="flex flex-col gap-4">
                <div>
                    <form.Field name="visibility">
                        {(field) => (
                            <VisibilityFormToggle
                                defaultValue={field.state.value}
                                onChange={field.handleChange}
                            />
                        )}
                    </form.Field>
                </div>
                <div>
                    <form.Field name="label">
                        {(field) => (
                            <label>
                                <span className="block">Label</span>
                                <input
                                    type="text"
                                    className="input-basic"
                                    value={field.state.value}
                                    onChange={(e) =>
                                        field.handleChange(
                                            e.target.value.trimStart(),
                                        )
                                    }
                                    placeholder="Project label..."
                                    required
                                />
                            </label>
                        )}
                    </form.Field>
                </div>
                <div>
                    <form.Field name="description">
                        {(field) => (
                            <label>
                                <span className="block">Description</span>
                                <textarea
                                    className="input-basic"
                                    value={field.state.value}
                                    onChange={(e) =>
                                        field.handleChange(
                                            e.target.value.trimStart(),
                                        )
                                    }
                                    placeholder="Project description..."
                                />
                            </label>
                        )}
                    </form.Field>
                </div>
            </div>
            <div className="pt-4">
                <button type="submit" className="btn-submit">
                    Save
                </button>
            </div>
        </form>
    );
}

type ProjectUserPermissions = Record<ProjectPermission, boolean>;
function newProjectUserPermissions(): ProjectUserPermissions {
    return {
        [ProjectPermissionOwner]: false,
        [ProjectPermissionRead]: false,
        [ProjectPermissionModify]: false,
        [ProjectPermissionDataCreate]: false,
        [ProjectPermissionDataGroupCreate]: false,
    };
}

type UserPermissions = {
    user: UUIDTypes;
    permissions: ProjectUserPermissions;
};
function useFormProjectPermissions(
    project: UUIDTypes,
    permissions: {
        [key: string]: ProjectPermission[];
    },
) {
    const permissionsList = new Array<UserPermissions>();
    for (const userId of Object.keys(permissions)) {
        const userPermissions = newProjectUserPermissions();
        for (const perm of permissions[userId]!) {
            userPermissions[perm] = true;
        }

        permissionsList.push({
            user: userId,
            permissions: userPermissions,
        });
    }

    return useForm({
        defaultValues: {
            permissions: permissionsList,
            removed: new Array<UUIDTypes>(),
        },
        onSubmit: async ({ value, formApi }) => {
            if (formApi.state.isPristine) {
                return;
            }

            const removed = value.removed;
            const modify = new Map();
            const original = formApi.options.defaultValues!;
            for (const { user, permissions } of value.permissions) {
                const oval = original.permissions.find(
                    (orig) => orig.user === user,
                );
                const permissionsList = [];
                if (permissions[ProjectPermissionOwner]) {
                    permissionsList.push(ProjectPermissionOwner);
                } else {
                    for (const [perm, active] of Object.entries(permissions)) {
                        if (active) {
                            permissionsList.push(perm);
                        }
                    }
                }

                if (oval && permissionsList.length === 0) {
                    removed.push(user);
                } else if (oval) {
                    const modified =
                        JSON.stringify(oval.permissions) !==
                        JSON.stringify(permissions);
                    if (modified) {
                        modify.set(user, permissionsList);
                    }
                } else {
                    modify.set(user, permissionsList);
                }
            }

            const update = {
                Remove: removed,
                Set: Object.fromEntries(modify),
            } as ProjectUserPermissionsUpdateDirectives;

            await projectService
                .projectUserPermissionsUpdate(project, update)
                .then(() => {
                    formApi.reset({
                        permissions: value.permissions,
                        removed: [],
                    });
                    toast.success("Project user permissions updated");
                })
                .catch((err) => {
                    toast.error(err);
                });
        },
    });
}
type useFormProjectPermissionsApi = ReturnType<
    typeof useFormProjectPermissions
>;

interface ProjectPermissionsProps extends ComponentProps<"div"> {
    project: UUIDTypes;
    permissions: { [key: string]: ProjectPermission[] };
    users: User[];
}
function ProjectPermissions({
    project,
    permissions,
    users: initialUsers,
}: ProjectPermissionsProps) {
    const form = useFormProjectPermissions(project, permissions);
    const [userSearchOpen, setUserSearchOpen] = useState(false);
    const [users, setUsers] = useState(initialUsers);
    const [userQuery, setUserQuery] = useState("");

    function toggleUserSearch(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        const opening = !userSearchOpen;
        setUserSearchOpen(opening);
        if (!opening) {
            setUserQuery("");
        }
    }

    return (
        <div className="pt-8">
            <div>
                <div className="text-lg px-4 flex gap-2">
                    <h3>User permissions</h3>
                    <div>
                        <button
                            type="button"
                            className={classNames({
                                "btn-cmd": true,
                                "bg-primary-300 border-primary-400 dark:bg-primary-700 dark:border-primary-600":
                                    userSearchOpen,
                            })}
                            onMouseDown={toggleUserSearch}
                        >
                            <Icon.Plus />
                        </button>
                    </div>
                </div>
                <UserSearch
                    form={form}
                    userQuery={userQuery}
                    setUserQuery={setUserQuery}
                    userSearchOpen={userSearchOpen}
                    setUserSearchOpen={setUserSearchOpen}
                    users={users}
                    setUsers={setUsers}
                />
            </div>
            <ProjectUserPermissionsList
                form={form}
                permissions={permissions}
                users={users}
                className="px-4 pt-2"
            />
        </div>
    );
}

interface UserSearchProps {
    form: useFormProjectPermissionsApi;
    userQuery: string;
    setUserQuery: React.Dispatch<React.SetStateAction<string>>;
    userSearchOpen: boolean;
    setUserSearchOpen: React.Dispatch<React.SetStateAction<boolean>>;
    users: User[];
    setUsers: React.Dispatch<React.SetStateAction<User[]>>;
}
function UserSearch({
    form,
    userQuery,
    setUserQuery,
    userSearchOpen,
    setUserSearchOpen,
    setUsers,
    users,
}: UserSearchProps) {
    const [foundUsers, setFoundUsers] = useState(new Array<User>());

    function setUserFilter(usersFound: User[], query: string) {
        const otherUsers = usersFound.filter(
            (userFound) => !users.find((user) => user.Id === userFound.Id),
        );
        setFoundUsers(otherUsers);
        setUserQuery(query);
    }

    function addUser(e: MouseEvent<HTMLButtonElement>, user: User) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        setUserSearchOpen(false);
        setUserQuery("");
        setUsers([...users, user]);
        form.pushFieldValue("permissions", {
            user: user.Id,
            permissions: newProjectUserPermissions(),
        });
    }

    return (
        <div
            className={classNames({
                "relative transition-[height] pt-2": true,
                "h-0 overflow-hidden": !userSearchOpen,
            })}
        >
            <UserSearchComponent
                onFilter={setUserFilter}
                className="px-4 pb-2"
            />
            {userQuery.trim().length > 0 && foundUsers.length === 0 ? (
                <div className="px-4 text-secondary">(No users found)</div>
            ) : (
                <ul className="px-4">
                    {foundUsers.map((user) => {
                        return (
                            <li>
                                <div className="flex gap-4">
                                    <div>
                                        <button
                                            type="button"
                                            className="btn-cmd"
                                            onMouseDown={(e) =>
                                                addUser(e, user)
                                            }
                                        >
                                            <Icon.Plus />
                                        </button>
                                    </div>
                                    {user.Name ? (
                                        <div>
                                            <span>{user.Name}</span>
                                            <span className="text-secondary pl-2">
                                                &lt;
                                                <a
                                                    href={`mailto:${user.Email}`}
                                                    target="_blank"
                                                    className="hover:underline"
                                                >
                                                    {user.Email}
                                                </a>
                                                &gt;
                                            </span>
                                        </div>
                                    ) : (
                                        <a
                                            href={`mailto:${user.Email}`}
                                            target="_blank"
                                            className="hover:underline"
                                        >
                                            {user.Email}
                                        </a>
                                    )}
                                </div>
                            </li>
                        );
                    })}
                </ul>
            )}
        </div>
    );
}

interface ProjectUserPermissionsListProps extends ComponentProps<"form"> {
    form: useFormProjectPermissionsApi;
    permissions: { [key: string]: ProjectPermission[] };
    users: User[];
}
function ProjectUserPermissionsList({
    form,
    permissions,
    users,
    ...props
}: ProjectUserPermissionsListProps) {
    const { data: projectPermissions } = useSuspenseQuery({
        queryKey: [QUERY_KEY_PROJECT_PERMISSIONS],
        queryFn: appService.projectPermissions,
    });

    function submit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        form.handleSubmit();
    }

    return (
        <form onSubmit={submit} {...props}>
            <ul className="grid gap-x-4 gap-y-2 grid-cols-[max-content_max-content_auto]">
                <form.Field name="permissions" mode="array">
                    {(values) => {
                        return values.state.value.map(
                            ({ user: userId }, idx) => {
                                const user = users.find((u) => u.Id === userId);
                                if (!user) {
                                    throw new Error("invalid user id");
                                }

                                return (
                                    <ProjectUserPermissionsItem
                                        form={form}
                                        idx={idx}
                                        user={user}
                                        projectPermissions={projectPermissions}
                                    />
                                );
                            },
                        );
                    }}
                </form.Field>
            </ul>
            {form.getFieldValue("removed").length === 0 ? null : (
                <div>
                    <div>
                        <h3 className="font-semibold">Removed</h3>
                    </div>
                    <ul>
                        <form.Field name="removed" mode="array">
                            {(field) => {
                                return field.state.value.map((userId) => {
                                    const user = users.find(
                                        (user) => user.Id === userId,
                                    );
                                    if (!user) {
                                        throw new Error("invalid user id");
                                    }
                                    return (
                                        <li>
                                            {user.Name ? (
                                                <>
                                                    {user.Name}
                                                    <span className="pl-2 text-secondary">
                                                        &lt;
                                                        <a
                                                            href={`mailto:${user.Email}`}
                                                            target="_blank"
                                                            className="hover:underline"
                                                        >
                                                            {user.Email}
                                                        </a>
                                                        &gt;
                                                    </span>
                                                </>
                                            ) : (
                                                <a
                                                    href={`mailto:${user.Email}`}
                                                    target="_blank"
                                                    className="hover:underline"
                                                >
                                                    user.Email
                                                </a>
                                            )}
                                        </li>
                                    );
                                });
                            }}
                        </form.Field>
                    </ul>
                </div>
            )}
            <div className="pt-4">
                <button type="submit" className="btn-submit">
                    Save
                </button>
            </div>
        </form>
    );
}

interface ProjectUserPermissionsItemProps extends ComponentProps<"li"> {
    form: useFormProjectPermissionsApi;
    idx: number;
    user: User;
    projectPermissions: ProjectPermissionRx[];
}
function ProjectUserPermissionsItem({
    form,
    idx,
    user,
    projectPermissions,
    className,
    ...props
}: ProjectUserPermissionsItemProps) {
    function toggleValue(permission: ProjectPermission) {
        const { user: userId, permissions: userPermissions } =
            form.state.values.permissions[idx]!;
        const update = newProjectUserPermissions();
        for (const [key, active] of Object.entries(userPermissions)) {
            update[key as ProjectPermission] = active;
        }
        update[permission] = !update[permission];

        form.setFieldValue(`permissions[${idx}]`, {
            user: userId,
            permissions: update,
        });
    }

    function toggleOwner() {
        const { user, permissions } = form.state.values.permissions[idx]!;
        if (permissions[ProjectPermissionOwner]) {
            const otherOwners = form.state.values.permissions.filter((v) => {
                const { user: u, permissions: p } = v;
                return u !== user && p[ProjectPermissionOwner];
            });
            if (otherOwners.length === 0) {
                toast.warning("Project must have at least one owner");
                return;
            }
        }

        toggleValue(ProjectPermissionOwner);
    }

    function remove(e: MouseEvent<HTMLButtonElement>, idx: number) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        const { user, permissions } = form.state.values.permissions[idx]!;
        if (permissions[ProjectPermissionOwner]) {
            const otherOwners = form.state.values.permissions.filter((v) => {
                const { user: u, permissions: p } = v;
                return u !== user && p[ProjectPermissionOwner];
            });
            if (otherOwners.length === 0) {
                toast.warning("Project must have at least one owner");
                return;
            }
        }

        form.pushFieldValue("removed", user);
        form.removeFieldValue("permissions", idx);
    }

    let projectPermOwner: ProjectPermissionRx,
        projectPermRead: ProjectPermissionRx,
        projectPermModify: ProjectPermissionRx,
        projectPermDataCreate: ProjectPermissionRx,
        projectPermDataGroupCreate: ProjectPermissionRx;
    for (const perm of projectPermissions) {
        switch (perm.Id) {
            case ProjectPermissionOwner:
                projectPermOwner = perm;
                break;
            case ProjectPermissionRead:
                projectPermRead = perm;
                break;
            case ProjectPermissionModify:
                projectPermModify = perm;
                break;
            case ProjectPermissionDataCreate:
                projectPermDataCreate = perm;
                break;
            case ProjectPermissionDataGroupCreate:
                projectPermDataGroupCreate = perm;
                break;
            default:
                throw new Error(`invalid project permission ${perm.Id}`);
        }
    }

    return (
        <form.Field name={`permissions[${idx}]`}>
            {(field) => {
                const { user: userId, permissions: userPermissions } =
                    field.state.value;

                const isOwner = userPermissions[ProjectPermissionOwner];

                return (
                    <li
                        key={uuidToString(userId)}
                        className={`grid col-span-full grid-cols-subgrid ${className}`}
                        {...props}
                    >
                        <div className="font-bold col-1">
                            {user.Name ?? user.Email}
                        </div>
                        <div className="col-2">
                            <ul className="flex gap-2">
                                <li>
                                    <label title={projectPermOwner.Description}>
                                        <input
                                            type="checkbox"
                                            value={ProjectPermissionOwner}
                                            checked={isOwner}
                                            onChange={toggleOwner}
                                        />
                                        <span className="pl-2">
                                            {projectPermOwner.Label}
                                        </span>
                                    </label>
                                </li>
                                <li>
                                    <label title={projectPermRead.Description}>
                                        <input
                                            type="checkbox"
                                            value={ProjectPermissionRead}
                                            checked={
                                                userPermissions[
                                                    ProjectPermissionRead
                                                ]
                                            }
                                            onChange={() =>
                                                toggleValue(
                                                    ProjectPermissionRead,
                                                )
                                            }
                                            disabled={isOwner}
                                        />
                                        <span className="pl-2">
                                            {projectPermRead.Label}
                                        </span>
                                    </label>
                                </li>
                                <li>
                                    <label
                                        title={projectPermModify.Description}
                                    >
                                        <input
                                            type="checkbox"
                                            value={ProjectPermissionModify}
                                            checked={
                                                userPermissions[
                                                    ProjectPermissionModify
                                                ]
                                            }
                                            onChange={() =>
                                                toggleValue(
                                                    ProjectPermissionModify,
                                                )
                                            }
                                            disabled={isOwner}
                                        />
                                        <span className="pl-2">
                                            {projectPermModify.Label}
                                        </span>
                                    </label>
                                </li>
                                <li>
                                    <label
                                        title={
                                            projectPermDataCreate.Description
                                        }
                                    >
                                        <input
                                            type="checkbox"
                                            value={ProjectPermissionDataCreate}
                                            checked={
                                                userPermissions[
                                                    ProjectPermissionDataCreate
                                                ]
                                            }
                                            onChange={() =>
                                                toggleValue(
                                                    ProjectPermissionDataCreate,
                                                )
                                            }
                                            disabled={isOwner}
                                        />
                                        <span className="pl-2">
                                            {projectPermDataCreate.Label}
                                        </span>
                                    </label>
                                </li>
                                <li>
                                    <label
                                        title={
                                            projectPermDataGroupCreate.Description
                                        }
                                    >
                                        <input
                                            type="checkbox"
                                            value={
                                                ProjectPermissionDataGroupCreate
                                            }
                                            checked={
                                                userPermissions[
                                                    ProjectPermissionDataGroupCreate
                                                ]
                                            }
                                            onChange={() =>
                                                toggleValue(
                                                    ProjectPermissionDataGroupCreate,
                                                )
                                            }
                                            disabled={isOwner}
                                        />
                                        <span className="pl-2">
                                            {projectPermDataGroupCreate.Label}
                                        </span>
                                    </label>
                                </li>
                            </ul>
                        </div>
                        <div className="col-3">
                            <button
                                type="button"
                                className="btn-cmd"
                                onMouseDown={(e) => remove(e, idx)}
                            >
                                <Icon.Minus />
                            </button>
                        </div>
                    </li>
                );
            }}
        </form.Field>
    );
}
