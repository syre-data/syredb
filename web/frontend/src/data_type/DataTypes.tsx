import { useSuspenseQuery } from "@tanstack/react-query";
import * as common from "@/common";
import data_service from "@/service/data.service";
import {
    ErrorBoundary,
    type FallbackProps as ErrorBoundaryProps,
} from "react-error-boundary";
import { Loading, StandardError } from "@/components";
import { Suspense, useContext } from "react";
import * as types from "@/types";
import icon from "@/icon";
import classNames from "classnames";
import { Link } from "react-router";
import { Context } from "@/AppStateContext";
import { MainNav, PageDataTypes } from "@/components/Nav";

export default function () {
    return (
        <div className="flex">
            <MainNav
                current={PageDataTypes}
                className="sticky top-0 h-screen py-2"
            />
            <main className="grow">
                <ErrorBoundary FallbackComponent={DataTypesError}>
                    <Suspense fallback={<Loading className="px-4 pt-4" />}>
                        <DataTypes />
                    </Suspense>
                </ErrorBoundary>
            </main>
        </div>
    );
}

function DataTypesError({ error, resetErrorBoundary }: ErrorBoundaryProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data types"}
        />
    );
}

function DataTypes() {
    const { data: data_types } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_TYPES],
        queryFn: data_service.dataTypesGetAll,
    });

    const ctx = useContext(Context);
    const user = ctx.user;

    const canCreateType = common.hasDbPermission(
        types.DbPermissionDataTypeCreate,
        user.DbPermissions,
    );
    return (
        <div>
            <div className="px-4 pt-2 flex justify-between">
                <div className="flex gap-2 items-center">
                    <h1 className="title">Data types</h1>
                    <div>
                        {canCreateType ? (
                            <Link to="/data-type/create">
                                <button type="button" className="btn-cmd">
                                    <icon.Plus />
                                </button>
                            </Link>
                        ) : null}
                    </div>
                </div>
            </div>
            {data_types.length === 0 ? (
                <DataTypesEmpty />
            ) : (
                <DataTypesContent data_types={data_types} />
            )}
        </div>
    );
}

function DataTypesEmpty() {
    return (
        <div className="px-4">
            <p>No data types</p>
            <p>
                Create one by clicking the <icon.Plus className="inline" />{" "}
                above
            </p>
        </div>
    );
}

interface DataTypesContentProps {
    data_types: types.DataType[];
}
function DataTypesContent({ data_types }: DataTypesContentProps) {
    return (
        <table className="table-std">
            <tbody>
                {data_types.map((type) => (
                    <DataTypeItem key={type.Id.toString()} data_type={type} />
                ))}
            </tbody>
        </table>
    );
}

interface DataTypeItemProps {
    data_type: types.DataType;
}
function DataTypeItem({ data_type }: DataTypeItemProps) {
    return (
        <tr
            className={classNames({
                group: true,
                "text-secondary": !data_type.Active,
            })}
        >
            <td className="whitespace-nowrap w-0">{data_type.Label}</td>
            <td className="whitespace-nowrap w-0">
                {data_type.Storage === types.DataStorageInternal ? (
                    <icon.Columns
                        className="inline-block"
                        title="Table storage"
                    />
                ) : (
                    <icon.Files className="inline-block" title="File storage" />
                )}
            </td>
            <td className="">{data_type.Description}</td>
            <td>
                <Link
                    to={`/data-type/${data_type.Id}`}
                    className="invisible group-hover:visible"
                >
                    <button type="button" className="btn-cmd">
                        <icon.Eye />
                    </button>
                </Link>
            </td>
        </tr>
    );
}
