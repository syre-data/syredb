import {
    hasDbPermission,
    QUERY_KEY_DATA_STATS,
    QUERY_KEY_DATA_SCAN,
} from "@/common";
import { Loading, StandardError } from "@/components";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import {
    DbPermissionDataCreate,
    OrderDirectionDescending,
    type DataOriginRx,
    type DataScanRecord,
    type DataStats,
    type DataType,
    type DataTypeTransformCmdRx,
    type DataTypeTransformRx,
    type Project,
    type User,
} from "@/types";
import { useForm } from "@tanstack/react-form";
import { useSuspenseQuery } from "@tanstack/react-query";
import classNames from "classnames";
import React, {
    Suspense,
    useContext,
    useState,
    type ComponentProps,
    type SubmitEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link } from "react-router";
import * as uuid from "uuid";
import DataBrowserTableView from "./DataBrowserTable";
import { MainNav, PageDataBrowser } from "@/components/Nav";
import { Context } from "@/AppStateContext";

export default function () {
    return (
        <ErrorBoundary FallbackComponent={DataBrowserError}>
            <Suspense fallback={<Loading className="px-4 pt-2" />}>
                <DataBroswer />
            </Suspense>
        </ErrorBoundary>
    );
}

function DataBrowserError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data"}
        />
    );
}

interface DataBroswerProps {}
function DataBroswer({}: DataBroswerProps) {
    const scanOptionsDefault = {
        limit: 100,
        orderby: [{ Column: "timestamp", Direction: OrderDirectionDescending }],
    };
    const { data: resources } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_SCAN, scanOptionsDefault],
        queryFn: async () => dataService.dataScan(scanOptionsDefault),
    });
    const { data: dataStats } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_STATS],
        queryFn: dataService.dataStats,
    });

    return (
        <div className="flex">
            <MainNav
                current={PageDataBrowser}
                className="sticky top-0 h-screen py-2"
            />
            <div className="grow w-0">
                <h1 className="title px-4 pt-2">Data browser</h1>
                <HeaderCards dataStats={dataStats} className="pt-4 px-4" />
                <DataBrowserTable
                    data={resources.Data}
                    origins={resources.Origins}
                    dataTypes={resources.DataTypes}
                    users={resources.Users}
                    transforms={resources.Transforms}
                    transformCmds={resources.TransformCmds}
                    projects={resources.Projects}
                    className="pt-8"
                />
            </div>
        </div>
    );
}

interface HeaderCardsProps extends ComponentProps<"div"> {
    dataStats: DataStats;
}
function HeaderCards({ dataStats, className, ...props }: HeaderCardsProps) {
    let totalDataCount = 0;
    for (const count of Object.values(dataStats.DataTypeRecordCount)) {
        totalDataCount += count;
    }
    const dataTypeCount = Object.keys(dataStats.DataTypes).length;
    return (
        <div className={`flex gap-4 ${className}`} {...props}>
            <div className="card">
                <div className="px-4 pt-2">Data records</div>
                <div className="flex items-center justify-end px-4 pb-2 text-right text-lg font-bold">
                    <div className="pr-2">
                        <Icon.Files />
                    </div>
                    <div>{totalDataCount}</div>
                </div>
            </div>
            <div className="card">
                <div className="px-4 pt-2">Data types</div>
                <div className="flex items-center justify-end px-4 pb-2 text-right text-lg font-bold">
                    <div className="pr-2">
                        <Icon.DataType />
                    </div>
                    <div>{dataTypeCount}</div>
                </div>
            </div>
        </div>
    );
}

interface DataBrowserTableProps extends ComponentProps<"div"> {
    data: DataScanRecord[];
    origins: DataOriginRx[];
    dataTypes: DataType[];
    users: User[];
    transforms: DataTypeTransformRx[];
    transformCmds: DataTypeTransformCmdRx[];
    projects: Project[];
}
function DataBrowserTable({
    data,
    origins,
    dataTypes,
    users,
    transforms,
    transformCmds,
    projects,
    className,
    ...props
}: DataBrowserTableProps) {
    const ctx = useContext(Context);
    const [dataFilter, setDataFilter] = useState<null | uuid.UUIDTypes[]>(null);

    const canCreateData = hasDbPermission(
        DbPermissionDataCreate,
        ctx.user.DbPermissions,
    );
    return (
        <div className={`group/table-wrapper ${className}`} {...props}>
            <div className="px-4 flex gap-2 items-center">
                <h2 className="text-xl">Data</h2>
                {canCreateData && (
                    <div>
                        <Link
                            to={`/data/create`}
                            className="inline-block btn-cmd"
                            title="Create data"
                        >
                            <Icon.Plus />
                        </Link>
                    </div>
                )}
                <DataQuery
                    setDataFilter={setDataFilter}
                    className={classNames({
                        "invisible group-hover/table-wrapper:visible in-focus-within:visible": true,
                        visible: dataFilter,
                    })}
                />
            </div>
            {data.length === 0 ? (
                <DataEmpty
                    canCreateData={canCreateData}
                    className="pt-4 px-4"
                />
            ) : (
                <div className="pt-4">
                    <DataBrowserTableView
                        data={data}
                        relations={{}}
                        dataTypes={dataTypes}
                        origins={origins}
                        users={users}
                        transforms={transforms}
                        transformCmds={transformCmds}
                        projects={projects}
                        filter={dataFilter}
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
    setDataFilter: React.Dispatch<
        React.SetStateAction<
            uuid.UUIDTypes<Uint8Array<ArrayBufferLike>>[] | null
        >
    >;
    className?: string;
}
function DataQuery({ setDataFilter, className }: DataQueryProps) {
    const form = useForm({
        defaultValues: { query: "" },
        onSubmit: async ({ value }) => {
            const results = await dataService.query(value.query.trim());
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
interface DataEmptyProps extends ComponentProps<"div"> {
    canCreateData: boolean;
}
function DataEmpty({ canCreateData, ...props }: DataEmptyProps) {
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
