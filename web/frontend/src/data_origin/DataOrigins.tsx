import { Context } from "@/AppStateContext";
import {
    hasDbPermission,
    QUERY_KEY_DATA_ORIGINS,
    QUERY_KEY_DATA_TYPES,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import { ActiveBadge } from "@/components/Active";
import { MainNav, PageDataOrigins } from "@/components/Nav";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import {
    DbPermissionDataOriginCreate,
    DbPermissionDataOriginModify,
    type DataOrigin,
} from "@/types";
import { useSuspenseQuery } from "@tanstack/react-query";
import classNames from "classnames";
import { Suspense, useContext, type ComponentProps } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link } from "react-router";
import type { UUIDTypes } from "uuid";

export default function () {
    const ctx = useContext(Context);
    const canCreateDataOrigin = hasDbPermission(
        DbPermissionDataOriginCreate,
        ctx.user.DbPermissions,
    );

    return (
        <div className="flex">
            <MainNav
                current={PageDataOrigins}
                className="sticky top-0 h-screen py-2"
            />
            <main className="grow">
                <div className="px-4 pt-2 flex justify-between">
                    <div className="flex gap-2 items-center">
                        <h1 className="title">Data origins</h1>
                        <div className="h-full">
                            {canCreateDataOrigin && (
                                <Link
                                    to="/data-origin/create"
                                    className="inline-block btn-cmd align-middle"
                                    title="Create a new data origin"
                                >
                                    <Icon.Plus />
                                </Link>
                            )}
                        </div>
                    </div>
                </div>
                <ErrorBoundary FallbackComponent={DataOriginsError}>
                    <Suspense fallback={<Loading className="px-4 pt-2" />}>
                        <DataOrigins canCreate={canCreateDataOrigin} />
                    </Suspense>
                </ErrorBoundary>
            </main>
        </div>
    );
}

function DataOriginsError({ resetErrorBoundary, error }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data origins"}
        />
    );
}

interface DataOriginsProps {
    canCreate: boolean;
}
function DataOrigins({ canCreate }: DataOriginsProps) {
    const { data: origins } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_ORIGINS],
        queryFn: dataService.dataOrigins,
    });

    if (origins.length === 0) {
        return <DataOriginsEmpty canCreate={canCreate} className="px-4" />;
    } else {
        return <DataOriginsTable origins={origins} />;
    }
}

interface DataOriginsEmptyProps extends ComponentProps<"div"> {
    canCreate: boolean;
}
function DataOriginsEmpty({ canCreate, ...props }: DataOriginsEmptyProps) {
    if (canCreate) {
        return (
            <div {...props}>
                <p>You have not created any data origins yet</p>
                <p>
                    Click on the <Icon.Plus className="inline" /> to create your
                    first one
                </p>
            </div>
        );
    } else {
        <div {...props}>
            <p>No data origins exist yet</p>
        </div>;
    }
}

interface DataOriginsTableProps {
    origins: DataOrigin[];
}
function DataOriginsTable({ origins }: DataOriginsTableProps) {
    const ctx = useContext(Context);
    const { data: dataTypes } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });

    const canModifyDataOrigin = hasDbPermission(
        DbPermissionDataOriginModify,
        ctx.user.DbPermissions,
    );
    return (
        <table className="table-std">
            <tbody>
                {origins.map((origin) => (
                    <tr
                        key={origin.Id.toString()}
                        className={classNames({
                            group: true,
                            "gray-600 dark:gray-300": !origin.Active,
                        })}
                    >
                        <td className="font-semibold text-nowrap w-0">
                            {origin.Label}
                        </td>
                        <td>
                            <ActiveBadge active={origin.Active} />
                        </td>
                        <td>{origin.Description}</td>
                        <td>
                            <div className="flex gap-2 items-center">
                                {origin.DataTypes.map((dtype_id: UUIDTypes) => {
                                    const dataType = dataTypes.find(
                                        (dtype) => dtype.Id === dtype_id,
                                    )!;
                                    return (
                                        <Link
                                            key={uuidToString(dataType.Id)}
                                            to={`/data-type/${uuidToString(dataType.Id)}`}
                                            className={
                                                "px-4 rounded-full bg-primary-600 dark:bg-primary-700 \
                                            hover:bg-primary-700 dark:hover:bg-primary-800"
                                            }
                                            title={dataType.Description}
                                        >
                                            {dataType.Label}
                                        </Link>
                                    );
                                })}
                            </div>
                        </td>
                        <td>
                            <div className="invisible group-hover:visible">
                                {canModifyDataOrigin ? (
                                    <Link
                                        to={`/data-origin/${origin.Id}/edit`}
                                        title="Edit"
                                        className="inline-block btn-cmd"
                                    >
                                        <Icon.Pen />
                                    </Link>
                                ) : null}
                            </div>
                        </td>
                    </tr>
                ))}
            </tbody>
        </table>
    );
}
