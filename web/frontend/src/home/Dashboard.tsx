import * as types from "@/types";
import { Suspense, type ComponentProps } from "react";
import { ErrorBoundary } from "react-error-boundary";
import type {
    FallbackProps as ErrorBoundaryProps,
    FallbackProps,
} from "react-error-boundary";
import { Link } from "react-router";
import icon from "../icon";
import * as common from "../common";
import { useSuspenseQuery } from "@tanstack/react-query";
import projectService from "@/service/project.service";
import data_service from "@/service/data.service";
import { Loading, StandardError } from "@/components";
import { toast } from "sonner";
import { AppError } from "@/errors";
import { MainNav, PageDashboard } from "@/components/Nav";
import Icon from "../icon";
import UserDisplay from "@/components/UserDisplay";

export default function () {
    return (
        <div className="flex">
            <MainNav
                current={PageDashboard}
                className="sticky top-0 h-screen py-2"
            />
            <main className="grow py-2 flex flex-col gap-4 bg-gray-100 dark:bg-gray-900">
                <UserProjects />
                <OrphanedData />
                <RecentData />
            </main>
        </div>
    );
}

function UserProjects() {
    return (
        <div>
            <div className="flex gap-2 items-baseline px-4">
                <h3 className="pb-2 text-lg font-bold">Your projects</h3>
                <div className="flex gap-1">
                    <Link to="/project/create">
                        <button
                            type="button"
                            className="btn-cmd block"
                            title="Create new project"
                        >
                            <icon.Plus />
                        </button>
                    </Link>
                </div>
            </div>
            <div>
                <ErrorBoundary FallbackComponent={UserProjectsError}>
                    <Suspense fallback={<UserProjectsLoading />}>
                        <UserProjectsInner />
                    </Suspense>
                </ErrorBoundary>
            </div>
        </div>
    );
}

function UserProjectsError({ error, resetErrorBoundary }: ErrorBoundaryProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load your projects"}
        />
    );
}

function UserProjectsLoading() {
    return <div className="text-center">Loading projects</div>;
}

function UserProjectsInner() {
    const { data: projects } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_USER_PROJECTS],
        queryFn: projectService.userProjects,
    });

    return (
        <div>
            {projects.length == 0 ? (
                <UserProjectsEmpty />
            ) : (
                <UserProjectsDeck projects={projects} />
            )}
        </div>
    );
}

function UserProjectsEmpty() {
    return (
        <div className="text-center">
            <Link to="/project/create">
                <button
                    type="button"
                    className="cursor-pointer border px-2 py-0.5 rounded-sm"
                >
                    Create your first project
                </button>
            </Link>
        </div>
    );
}

interface UserProjectsDeckProps {
    projects: types.ProjectWithUserPermission[];
}
function UserProjectsDeck({ projects }: UserProjectsDeckProps) {
    return (
        <div className="flex gap-2 px-4">
            {projects.map((project) => (
                <ProjectCard
                    key={project.Project.Id.toString()}
                    project={project}
                />
            ))}
        </div>
    );
}

interface ProjectCardProps {
    project: types.ProjectWithUserPermission;
}
function ProjectCard({ project }: ProjectCardProps) {
    return (
        <div className="card">
            <Link to={`/project/${project.Project.Id}`}>
                <div className="px-4 py-2">
                    <div className="pb-2">
                        <h4 className="font-bold">{project.Project.Label}</h4>
                    </div>
                    <div>{project.Project.Description}</div>
                </div>
            </Link>
        </div>
    );
}

function OrphanedData() {
    return (
        <ErrorBoundary FallbackComponent={OrphanedDataError}>
            <Suspense fallback={<OrphandedDataLoading />}>
                <OrphanedDataInner />
            </Suspense>
        </ErrorBoundary>
    );
}

function OrphandedDataLoading() {
    return (
        <div className="px-4">
            <div className="card py-2">
                <h3 className="px-4 text-lg font-bold">Orphaned data</h3>
                <Loading className="px-4" />
            </div>
        </div>
    );
}

function OrphanedDataError({ error }: ErrorBoundaryProps) {
    if (error instanceof AppError) {
        console.error("SyreDB error", error.toObject());
    } else {
        console.error(error);
    }

    toast.error("Could not get orphaned data", {
        cancel: { label: "Cancel", onClick: () => {} },
    });
    return null;
}

function OrphanedDataInner() {
    const { data: resources } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_ORPHANED],
        queryFn: data_service.orphanedData,
    });

    return (
        resources.Data.length > 0 && (
            <div className="px-4 pt-2">
                <div className="card">
                    <div className="px-4 py-2 flex gap-2 items-baseline">
                        <h3 className="text-lg font-bold">Orphaned data</h3>
                        <div className="text-sm text-secondary">
                            (does not belong to a project)
                        </div>
                    </div>
                    <div className="pb-2">
                        <OrphanedDataList
                            data={resources.Data}
                            creators={resources.Creators}
                            dataTypes={resources.DataTypes}
                            children={resources.Children}
                            origins={resources.Origins}
                            users={resources.Users}
                            transforms={resources.Transforms}
                        />
                    </div>
                </div>
            </div>
        )
    );
}

interface OrphanedDataListProps {
    data: types.DataRx[];
    creators: types.DataCreatorRxs;
    dataTypes: types.DataType[];
    children: { [key: string]: types.DataRx[] };
    origins: types.DataOriginRx[];
    users: types.User[];
    transforms: types.DataTypeTransformRx[];
}
function OrphanedDataList({
    data,
    creators,
    dataTypes,
    children,
    origins,
    users,
    transforms,
}: OrphanedDataListProps) {
    return (
        <table className="table-compact w-full [&_th]:last:w-full [&_td]:last:w-full [&_td]:text-nowrap [&_th]:first:pl-4 [&_td]:first:pl-4">
            <thead>
                <tr>
                    <th>Type</th>
                    <th>Origin</th>
                    <th>Timestamp</th>
                    <th></th>
                    <th></th>
                </tr>
            </thead>
            <tbody>
                {data.map((data) => {
                    const data_id = common.uuidToString(data.Id);
                    const type = dataTypes.find((t) => data.Type == t.Id)!;
                    const d_children = children[data_id] ?? [];
                    switch (data.CreatorType) {
                        case types.DataCreatorTypeTransform:
                            const tCreator = creators.Transforms.find(
                                (rx) => rx.Data === data.Id,
                            );
                            if (tCreator === undefined) {
                                throw new Error(
                                    `invalid transform creator for data ${data_id}`,
                                );
                            }
                            const transform = transforms.find(
                                (transform) => transform.Id == tCreator.Creator,
                            );
                            if (transform === undefined) {
                                throw new Error(
                                    `invalid transform ${tCreator.Creator}`,
                                );
                            }
                            return (
                                <OrphanedDataItemTransform
                                    key={data_id}
                                    data={data}
                                    transform={transform}
                                    dataType={type}
                                    children={d_children}
                                />
                            );

                        case types.DataCreatorTypeUser:
                            const uCreator = creators.Users.find(
                                (creator) => creator.Data === data.Id,
                            );
                            if (uCreator === undefined) {
                                throw new Error(
                                    `invalid creator for data ${data_id}`,
                                );
                            }

                            const origin = origins.find(
                                (origin) => origin.Id === uCreator.Origin,
                            );
                            if (origin === undefined) {
                                throw new Error(
                                    `invalid origin for data ${data_id}`,
                                );
                            }
                            return (
                                <OrphanedDataItemUser
                                    key={data_id}
                                    data={data}
                                    origin={origin}
                                    dataType={type}
                                    children={d_children}
                                />
                            );
                        default:
                            throw new Error(
                                `invalid data creator type ${data.CreatorType} for data ${data_id}`,
                            );
                    }
                })}
            </tbody>
        </table>
    );
}

interface OrphanedDataItemTransformProps {
    data: types.DataRx;
    transform: types.DataTypeTransformRx;
    dataType: types.DataType;
    children: types.DataRx[];
}
function OrphanedDataItemTransform({
    data,
    transform,
    dataType,
    children,
}: OrphanedDataItemTransformProps) {
    return (
        <tr className="group hover:bg-gray-200 dark:hover:bg-gray-700">
            <td>
                <Link
                    to={`/data-type/${dataType.Id}`}
                    className="select-all hover:underline"
                    title={dataType.Description}
                >
                    {dataType.Label}
                </Link>
            </td>
            <td>
                <div className="flex gap-2 items-center">
                    <Icon.Function />
                    <Link
                        to={`data-type-transform/${transform.Id}`}
                        title={transform.Description || ""}
                        className="select-all hover:underline"
                    >
                        {transform.Label}
                    </Link>
                </div>
            </td>
            <td>
                <span className="select-all">
                    {common.timestampToString(data.Timestamp)}
                </span>
            </td>
            <td className="text-secondary">
                ({children.length} {children.length == 1 ? "child" : "children"}
                )
            </td>
            <td>
                <div className="invisible group-hover:visible flex gap-2 items-center leading-none">
                    <Link to={`/data/${data.Id}`} className="btn-cmd">
                        <icon.Eye className="inline" />
                    </Link>
                    <Link to={`/data/${data.Id}/edit`} className="btn-cmd">
                        <icon.Pen className="inline" />
                    </Link>
                </div>
            </td>
        </tr>
    );
}

interface OrphanedDataItemUserProps {
    data: types.DataRx;
    origin: types.DataOriginRx;
    dataType: types.DataType;
    children: types.DataRx[];
}
function OrphanedDataItemUser({
    data,
    origin,
    dataType,
    children,
}: OrphanedDataItemUserProps) {
    return (
        <tr className="group hover:bg-gray-200 dark:hover:bg-gray-700">
            <td>
                <Link
                    to={`/data-type/${dataType.Id}`}
                    className="select-all hover:underline"
                    title={dataType.Description || ""}
                >
                    {dataType.Label}
                </Link>
            </td>
            <td>
                <div className="flex gap-2 items-center">
                    <Icon.User />
                    <Link
                        to={`/data-origin/${origin.Id}`}
                        className="select-all hover:underline"
                        title={origin.Description}
                    >
                        {origin.Label}
                    </Link>
                </div>
            </td>
            <td>
                <span className="select-all">
                    {common.timestampToString(data.Timestamp)}
                </span>
            </td>
            <td className="text-secondary">
                ({children.length} {children.length == 1 ? "child" : "children"}
                )
            </td>
            <td>
                <div className="invisible group-hover:visible flex gap-2 items-center leading-none">
                    <Link to={`/data/${data.Id}`} className="btn-cmd">
                        <icon.Eye className="inline" />
                    </Link>
                    <Link to={`/data/${data.Id}/edit`} className="btn-cmd">
                        <icon.Pen className="inline" />
                    </Link>
                </div>
            </td>
        </tr>
    );
}

function RecentData() {
    return (
        <div className="px-4 group/recent-data">
            <div className="card">
                <div className="pt-2 flex items-baseline gap-2">
                    <h3 className="px-4 pb-2 text-lg font-bold">Recent data</h3>
                    <div className="invisible group-hover/recent-data:visible">
                        <Link
                            to="/data"
                            title="Browse data"
                            className={
                                "text-sm flex gap-1 items-center px-2 py-1 \
                                rounded-full border hover:bg-gray-200 dark:hover:bg-gray-700"
                            }
                        >
                            <Icon.MagnifyingGlass />
                            Browse all data
                        </Link>
                    </div>
                </div>
                <div className="pb-2">
                    <ErrorBoundary FallbackComponent={RecentDataError}>
                        <Suspense fallback={<Loading className="px-4" />}>
                            <RecentDataInner />
                        </Suspense>
                    </ErrorBoundary>
                </div>
            </div>
        </div>
    );
}

function RecentDataError({ resetErrorBoundary, error }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load recent data"}
        />
    );
}

function RecentDataInner() {
    const recentDataLimit = 10;
    const { data } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_RECENT, { limit: recentDataLimit }],
        queryFn: async () => await data_service.recentData(recentDataLimit),
    });

    return data.Data.length > 0 ? (
        <div className="px-4">
            <RecentDataTable data={data} />
        </div>
    ) : (
        <div className="px-4">No recent data</div>
    );
}

interface RecentDataTableProps {
    data: types.RecentDataResources;
}
function RecentDataTable({ data: resources }: RecentDataTableProps) {
    return (
        <table className="table-data">
            <thead>
                <tr className="[&_th]:bg-gray-200 dark:[&_th]:bg-gray-700">
                    <th className="rounded-tl-lg">Type</th>
                    <th>Origin</th>
                    <th>Timestamp</th>
                    <th>Creator</th>
                    <th>Projects</th>
                    <th className="rounded-tr-lg"></th>
                </tr>
            </thead>
            <tbody>
                {resources.Data.map((datum) => {
                    if (datum.Creator._type !== types.DataCreatorTypeUser) {
                        throw new Error("Recent data should only be user data");
                    }
                    const creator = resources.Users.find(
                        (user) => user.Id === datum.Creator.id,
                    );
                    const dtype = resources.DataTypes.find(
                        (dtype) => dtype.Id === datum.Type,
                    );
                    const origin = resources.Origins.find(
                        (origin) => origin.Id === datum.Creator.origin,
                    );
                    const project_memberships =
                        resources.ProjectMemberships.filter((membership) => {
                            return membership.Data === datum.Id;
                        });
                    const projects = resources.Projects.filter(
                        (project) =>
                            project_memberships.findIndex(
                                (membership) =>
                                    project.Id === membership.Project,
                            ) > -1,
                    );

                    return (
                        <RecentDataListItem
                            key={common.uuidToString(datum.Id)}
                            data={datum}
                            creator={creator}
                            dataType={dtype}
                            originType={datum.Creator.originType}
                            origin={origin}
                            projects={projects}
                        />
                    );
                })}
            </tbody>
        </table>
    );
}

interface RecentDataListItemProps extends ComponentProps<"tr"> {
    data: types.RecentDataRx;
    creator: types.User;
    dataType: types.DataType;
    originType: types.UserOriginType;
    origin?: types.DataOriginRx;
    projects: types.Project[];
}
function RecentDataListItem({
    data,
    creator,
    dataType,
    originType,
    origin,
    projects,
    className,
    ...props
}: RecentDataListItemProps) {
    let originLabel = origin?.Label as undefined | string | React.ReactElement;
    if (
        origin === undefined ||
        origin.Label === types.DATA_ORIGIN_WEB_CLIENT_LABEL
    ) {
        originLabel = (
            <span className="text-secondary">({common.LABEL_WEB_CLIENT})</span>
        );
    } else {
        switch (originType) {
            case types.UserOriginDirect:
                originLabel = (
                    <Link
                        to={`/data-origin/${origin.Id}`}
                        title={origin.Description}
                        className="hover:underline"
                    >
                        {origin.Label}
                    </Link>
                );
                break;
            case types.UserOriginWebClient:
                originLabel = (
                    <>
                        <Link
                            to={`/data-origin/${origin.Id}`}
                            title={origin.Description}
                            className="hover:underline"
                        >
                            {origin.Label}
                        </Link>{" "}
                        <span title="created via web client">*</span>
                    </>
                );
                break;
            default:
                throw new Error(`invalid user origin type ${originType}`);
        }
    }

    return (
        <tr
            className={`group even:bg-gray-200 dark:even:bg-gray-700 \
                hover:bg-primary-400 dark:hover:bg-primary-800 ${className}`}
            {...props}
        >
            <td>
                <Link
                    to={`/data-type/${dataType.Id}`}
                    className="select-all hover:underline"
                    title={dataType.Description}
                >
                    {dataType.Label}
                </Link>
            </td>
            <td>
                <span className="select-all">{originLabel}</span>
            </td>
            <td>
                <span className="select-all">
                    {common.timestampToString(data.Timestamp)}
                </span>
            </td>
            <td>
                <UserDisplay
                    userId={creator.Id}
                    email={creator.Email}
                    name={creator.Name}
                />
            </td>
            <td>
                {projects.length ? (
                    <div className="flex gap-2">
                        {projects.map((prj) => {
                            return (
                                <Link
                                    to={`/project/${prj.Id}`}
                                    key={common.uuidToString(prj.Id)}
                                    className="px-1 py-0.5 rounded hover:bg-gray-300 dark:hover:bg-gray-800 cursor-pointer"
                                    title={prj.Description}
                                >
                                    {prj.Label}
                                </Link>
                            );
                        })}
                    </div>
                ) : (
                    <span className="text-secondary">(no projects)</span>
                )}
            </td>
            <td>
                <div className="invisible group-hover:visible select-all flex gap-2 items-center leading-none">
                    <Link
                        to={`/data/${data.Id}`}
                        className="btn-cmd align-bottom"
                        title="View data"
                    >
                        <icon.Eye className="inline" />
                    </Link>
                    <Link
                        to={`/data/${data.Id}/edit`}
                        className="btn-cmd align-bottom"
                        title="Edit data"
                    >
                        <icon.Pen className="inline" />
                    </Link>
                </div>
            </td>
        </tr>
    );
}
