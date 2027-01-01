import { Context } from "@/AppStateContext";
import {
    hasDbPermission,
    hasProjectPermission,
    MouseButton,
    QUERY_KEY_PROJECT_PERMISSIONS,
    QUERY_KEY_PROJECT_RESOURCES,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import UserDisplay from "@/components/UserDisplay";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import projectService from "@/service/project.service";
import {
    DbPermissionDataCreate,
    ProjectPermissionModify,
    type DataOriginRx,
    type DataPermission,
    type DataType,
    type DataTypeTransformCmdRx,
    type DataTypeTransformRx,
    type ProjectData,
    type ProjectPermission,
    type ProjectResources,
    type User,
} from "@/types";
import { useDismiss, useFloating, useInteractions } from "@floating-ui/react";
import { useForm } from "@tanstack/react-form";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import classNames from "classnames";
import React, {
    Suspense,
    useContext,
    useEffect,
    useState,
    type ComponentProps,
    type MouseEvent,
    type SubmitEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link, redirect, useParams } from "react-router";
import * as uuid from "uuid";
import ProjectDataTableView from "./ProjectDataTable";
import appService from "@/service/app.service";
import { toast } from "sonner";

export default function () {
    const { project_id: projectId } = useParams();
    if (!projectId) {
        console.error("project id not present");
        redirect("/");
        return;
    }

    return (
        <ErrorBoundary FallbackComponent={ProjectError}>
            <Suspense fallback={<Loading className="px-4 pt-2" />}>
                <Project projectId={projectId} className="pb-4" />
            </Suspense>
        </ErrorBoundary>
    );
}

function ProjectError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load project"}
        />
    );
}

interface ProjectProps extends ComponentProps<"main"> {
    projectId: uuid.UUIDTypes;
}
function Project({ projectId, ...props }: ProjectProps) {
    const ctx = useContext(Context);
    const { data: resources } = useSuspenseQuery({
        queryKey: [QUERY_KEY_PROJECT_RESOURCES, projectId],
        queryFn: async () => await projectService.projectResources(projectId),
    });

    const userPermissions = resources.Permissions[ctx.user.Id.toString()];
    if (!userPermissions) {
        throw new Error("could not get app state context");
    }

    const canModifyProject = hasProjectPermission(
        ProjectPermissionModify,
        userPermissions,
    );
    return (
        <main {...props}>
            <div className="px-4 pt-2 flex justify-between">
                <div className="flex gap-4 items-center">
                    <h1 className="title">{resources.Project.Label}</h1>
                    <div>
                        {canModifyProject ? (
                            <Link
                                to={`settings`}
                                title="Project settings"
                                className="btn-cmd inline-block"
                            >
                                <Icon.Gear />
                            </Link>
                        ) : null}
                    </div>
                </div>
                <div>
                    <div>
                        <Link to="/">
                            <button type="button" className="btn-cmd">
                                <Icon.Home />
                            </button>
                        </Link>
                    </div>
                </div>
            </div>
            <div className="px-4 text-secondary">
                {resources.Project.Description}
            </div>
            <HeaderCards resources={resources} className="pt-4 px-4" />
            <ProjectData
                projectId={projectId}
                data={resources.Data}
                relations={resources.DataRelations}
                types={resources.DataTypes}
                origins={resources.DataOrigins}
                users={resources.Users}
                transforms={resources.Transforms}
                transformCmds={resources.TransformCmds}
                userDataPermissions={resources.UserDataPermissions}
                className="pt-8"
            />
        </main>
    );
}

interface HeaderCardsProps extends ComponentProps<"div"> {
    resources: ProjectResources;
}
function HeaderCards({ resources, className, ...props }: HeaderCardsProps) {
    const queryClient = useQueryClient();
    const [userListOpen, setUserListOpen] = useState(false);
    const {
        refs,
        floatingStyles,
        context: ctxFloat,
    } = useFloating({
        placement: "right",
        open: userListOpen,
        onOpenChange: setUserListOpen,
    });
    const dismissUserList = useDismiss(ctxFloat);
    const { getReferenceProps, getFloatingProps } = useInteractions([
        dismissUserList,
    ]);

    async function fetchProjectPermissions() {
        queryClient.query({
            queryKey: [QUERY_KEY_PROJECT_PERMISSIONS],
            queryFn: appService.projectPermissions,
        });
    }

    function openUserList(e: MouseEvent<HTMLDivElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        setUserListOpen(true);
    }

    const dataCount = resources.Data.length;
    const collaboratorCount = Object.keys(resources.Permissions).length;
    return (
        <div className={`flex gap-4 ${className}`} {...props}>
            <div className="card">
                <div className="px-4 pt-2">Data count</div>
                <div className="flex items-center justify-end px-4 pb-2 text-right text-lg font-bold">
                    <div className="pr-2">
                        <Icon.Files />
                    </div>
                    <div>{dataCount}</div>
                </div>
            </div>
            <>
                <div
                    ref={refs.setReference}
                    className="card cursor-pointer"
                    onMouseDown={openUserList}
                    onMouseEnter={fetchProjectPermissions}
                    onFocus={fetchProjectPermissions}
                    {...getReferenceProps()}
                >
                    <div className="px-4 pt-2">Collaborators</div>
                    <div className="flex items-center justify-end px-4 pb-2 text-right text-lg font-bold">
                        <div className="pr-2">
                            <Icon.Users />
                        </div>
                        <div>{collaboratorCount}</div>
                    </div>
                </div>
                {userListOpen && (
                    <div
                        ref={refs.setFloating}
                        style={floatingStyles}
                        {...getFloatingProps()}
                        className="px-4 py-2 rounded border shadow dark:border-2"
                    >
                        <ErrorBoundary FallbackComponent={UserListError}>
                            <Suspense>
                                <CollaboratorList
                                    permissions={resources.Permissions}
                                    users={resources.Users}
                                />
                            </Suspense>
                        </ErrorBoundary>
                    </div>
                )}
            </>
        </div>
    );
}

function UserListError({ error }: FallbackProps) {
    console.error(error);
    toast.error("Could not get user list");
    return null;
}

interface CollaboratorListProps extends ComponentProps<"ul"> {
    permissions: { [key: string]: ProjectPermission[] };
    users: User[];
}
function CollaboratorList({
    permissions,
    users,
    className,
    ...props
}: CollaboratorListProps) {
    const { data: projectPermissionRxs } = useSuspenseQuery({
        queryKey: [QUERY_KEY_PROJECT_PERMISSIONS],
        queryFn: appService.projectPermissions,
    });

    const projectPermissions = new Map(
        projectPermissionRxs.map((perm) => [
            perm.Id,
            { label: perm.Label, description: perm.Description },
        ]),
    );

    return (
        <ul
            className={`grid grid-cols-[auto_auto] gap-x-2 gap-y-1 ${className}`}
            {...props}
        >
            {Object.entries(permissions).map(([user_id, permissions]) => {
                const user = users.find((user) => user.Id === user_id);
                if (!user) {
                    console.error(`invalid user ${user_id}`);
                    throw new Error("invalid user");
                }

                return (
                    <li
                        key={uuidToString(user_id)}
                        className="grid col-span-full grid-cols-subgrid"
                    >
                        <UserDisplay
                            userId={user.Id}
                            email={user.Email}
                            name={user.Name}
                            mailto={true}
                            className="col-1"
                        />
                        <div className="col-2">
                            <ul className="flex gap-2">
                                {permissions.map((permission) => {
                                    const perminfo =
                                        projectPermissions.get(permission)!;
                                    return (
                                        <li
                                            key={permission}
                                            className="text-sm rounded-full border px-2 py-0.5 bg-primary-600 text-white"
                                            title={perminfo.description}
                                        >
                                            {perminfo.label}
                                        </li>
                                    );
                                })}
                            </ul>
                        </div>
                    </li>
                );
            })}
        </ul>
    );
}

interface ProjectDataProps extends ComponentProps<"div"> {
    projectId: uuid.UUIDTypes;
    data: ProjectData[];
    relations: { [key: string]: uuid.UUIDTypes[] };
    types: DataType[];
    origins: DataOriginRx[];
    users: User[];
    transforms: DataTypeTransformRx[];
    transformCmds: DataTypeTransformCmdRx[];
    userDataPermissions: { [key: string]: DataPermission[] };
}
function ProjectData({
    projectId,
    data,
    relations,
    types,
    origins,
    users,
    transforms,
    transformCmds,
    userDataPermissions,
    className,
    ...props
}: ProjectDataProps) {
    const ctx = useContext(Context);
    const [dataFilter, setDataFilter] = useState<null | uuid.UUIDTypes[]>(null);
    const [highlightedData, setHighlightedData] = useState<{
        id: uuid.UUIDTypes;
    } | null>(null);

    useEffect(() => {
        if (!highlightedData) {
            return;
        }

        const timeout = window.setTimeout(() => setHighlightedData(null), 2500);
        return () => window.clearTimeout(timeout);
    }, [highlightedData]);

    function navigateToData(id: uuid.UUIDTypes) {
        setHighlightedData({ id });
        const rowId = `data-${uuidToString(id)}`;
        const row = document.getElementById(rowId);
        if (row) {
            row.scrollIntoView({ behavior: "smooth", block: "center" });
            return;
        }

        setDataFilter(null);
        window.requestAnimationFrame(() => {
            const target = document.getElementById(rowId);
            if (!target) {
                toast.error("Could not find data row");
                return;
            }
            target.scrollIntoView({ behavior: "smooth", block: "center" });
        });
    }

    const params = new URLSearchParams();
    params.append("project", uuidToString(projectId));
    const download = `/resource/project/data?${params}`;

    const canCreateData = hasDbPermission(
        DbPermissionDataCreate,
        ctx.user.DbPermissions,
    );
    return (
        <div className={`group/table-wrapper ${className}`} {...props}>
            <div className="px-4 flex gap-2 items-center">
                <h2 className="text-xl">Data</h2>
                <div className="flex gap-2">
                    {canCreateData && (
                        <div className="flex gap-2 items-center">
                            {/* <Link
                                to={`/project/${projectId}/data/insert`}
                                className="inline-block btn-cmd"
                                title="Insert data"
                            >
                                <Icon.Insert />
                            </Link> */}
                            <Link
                                to={`/project/${projectId}/data/create`}
                                className="inline-block btn-cmd"
                                title="Create new data"
                            >
                                <Icon.Plus />
                            </Link>
                        </div>
                    )}
                    <div
                        className={classNames({
                            "invisible group-hover/table-wrapper:visible in-focus-within:visible": true,
                            visible: dataFilter,
                        })}
                    >
                        {data.length === 0 ? (
                            <button
                                type="button"
                                className="btn-cmd"
                                title="Download all data (disabled)"
                                disabled
                            >
                                <Icon.Download />
                            </button>
                        ) : (
                            <a
                                href={download}
                                title="Download all data"
                                className="inline-block btn-cmd"
                            >
                                <Icon.Download />
                            </a>
                        )}
                    </div>
                </div>
                <DataQuery
                    projectId={projectId}
                    setDataFilter={setDataFilter}
                    className={classNames({
                        "invisible group-hover/table-wrapper:visible in-focus-within:visible": true,
                        visible: dataFilter,
                    })}
                />
            </div>
            {data.length === 0 ? (
                <ProjectDataEmpty
                    canCreateData={canCreateData}
                    className="pt-4 px-4"
                />
            ) : (
                <div className="pt-4">
                    <ProjectDataTableView
                        projectId={projectId}
                        data={data}
                        relations={relations}
                        types={types}
                        origins={origins}
                        users={users}
                        transforms={transforms}
                        transformCmds={transformCmds}
                        userDataPermissions={userDataPermissions}
                        filter={dataFilter}
                        onNavigateToData={navigateToData}
                        highlightedDataId={highlightedData?.id ?? null}
                    />
                </div>
            )}
        </div>
    );
}

interface DataQuery {
    type?: string | string[];
    property: Map<string, any>;
    label?: string;
    user?: string;
    owner?: string;
}

interface DataQueryProps {
    projectId: uuid.UUIDTypes;
    setDataFilter: React.Dispatch<
        React.SetStateAction<
            uuid.UUIDTypes<Uint8Array<ArrayBufferLike>>[] | null
        >
    >;
    className?: string;
}
function DataQuery({ projectId, setDataFilter, className }: DataQueryProps) {
    const form = useForm({
        defaultValues: { query: "" },
        onSubmit: async ({ value }) => {
            const results = await dataService.projectDataQueryFilter(
                projectId,
                value.query.trim(),
            );
            setDataFilter(results);
        },
    });

    function onsubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        e.stopPropagation();
        form.handleSubmit();
    }

    return (
        <form className={className} onSubmit={onsubmit}>
            <div>
                <label className="flex gap-1 items-center">
                    <Icon.MagnifyingGlass />
                    <form.Field name="query">
                        {(field) => {
                            return (
                                <input
                                    type="text"
                                    className="input-basic"
                                    value={field.value}
                                    onChange={(e) => {
                                        const val = e.target.value;
                                        if (!val) {
                                            setDataFilter(null);
                                        }
                                        field.handleChange(val);
                                    }}
                                />
                            );
                        }}
                    </form.Field>
                </label>
            </div>
        </form>
    );
}

interface ProjectDataEmptyProps extends ComponentProps<"div"> {
    canCreateData: boolean;
}
function ProjectDataEmpty({ canCreateData, ...props }: ProjectDataEmptyProps) {
    return (
        <div {...props}>
            <p>No data yet.</p>
            {canCreateData && (
                <p>
                    Click the <Icon.Plus className="inline" /> above to create
                    some.
                </p>
            )}
        </div>
    );
}
