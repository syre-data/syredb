import { Context } from "@/AppStateContext";
import { hasDbPermission, QUERY_KEY_DATA_ORIGINS } from "@/common";
import { Loading, StandardError } from "@/components";
import { MainNav, PageDataOrigins } from "@/components/Nav";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import {
    DbPermissionDataOriginCreate,
    DbPermissionDataOriginModify,
} from "@/types";
import { useSuspenseQuery } from "@tanstack/react-query";
import classNames from "classnames";
import { Suspense, useContext } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link } from "react-router";

export default function () {
    return (
        <div className="flex">
            <MainNav
                current={PageDataOrigins}
                className="sticky top-0 h-screen py-2"
            />
            <main className="grow">
                <ErrorBoundary FallbackComponent={DataOriginsError}>
                    <Suspense fallback={<Loading className="px-4 pt-2" />}>
                        <DataOrigins />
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

function DataOrigins() {
    const ctx = useContext(Context);
    const { data: origins } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_ORIGINS],
        queryFn: dataService.dataOrigins,
    });

    const canCreateDataOrigin = hasDbPermission(
        DbPermissionDataOriginCreate,
        ctx.user.DbPermissions,
    );
    const canModifyDataOrigin = hasDbPermission(
        DbPermissionDataOriginModify,
        ctx.user.DbPermissions,
    );
    return (
        <div>
            <div className="px-4 pt-2 flex justify-between">
                <div className="flex gap-2 items-center">
                    <h1 className="title">Data origins</h1>
                    <div className="h-full">
                        {canCreateDataOrigin ? (
                            <Link
                                to="/data-origin/create"
                                className="inline-block btn-cmd align-middle"
                            >
                                <Icon.Plus />
                            </Link>
                        ) : null}
                    </div>
                </div>
            </div>
            <div className="pt-2">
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
                                <td>{origin.Description}</td>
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
            </div>
        </div>
    );
}
