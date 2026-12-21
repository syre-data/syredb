import { Context } from "@/AppStateContext";
import {
    hasDbPermission,
    QUERY_KEY_DATA_TYPE_TRANSFORMS,
    QUERY_KEY_DATA_TYPES,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import { ActiveBadge } from "@/components/Active";
import {
    MainNav,
    PageDataTransforms as PageDataTypeTransforms,
} from "@/components/Nav";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import transformService from "@/service/transform.service";
import {
    DbPermissionDataTypeTransformCreate,
    DbPermissionDataTypeTransformModify,
    type DataType,
    type DataTypeTransform,
} from "@/types";
import { useSuspenseQuery } from "@tanstack/react-query";
import { Suspense, useContext, type ComponentProps } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link } from "react-router";

export default function () {
    return (
        <div className="flex">
            <MainNav
                current={PageDataTypeTransforms}
                className="sticky top-0 h-screen py-2"
            />
            <main className="grow">
                <ErrorBoundary FallbackComponent={DataTypeTransformsError}>
                    <Suspense fallback={<Loading className="px-4 pt-4" />}>
                        <DataTypeTransforms />
                    </Suspense>
                </ErrorBoundary>
            </main>
        </div>
    );
}

function DataTypeTransformsError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data type transforms"}
        />
    );
}

function DataTypeTransforms() {
    const { data: transforms } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPE_TRANSFORMS],
        queryFn: transformService.dataTypeTransformsGetAll,
    });

    const ctx = useContext(Context);
    const user = ctx.user;

    const canCreateTransform = hasDbPermission(
        DbPermissionDataTypeTransformCreate,
        user.DbPermissions,
    );
    const canModifyTransforms = hasDbPermission(
        DbPermissionDataTypeTransformModify,
        user.DbPermissions,
    );
    return (
        <div>
            <div className="flex justify-between px-4 pt-2">
                <div className="flex gap-2 items-center">
                    <h1 className="title">Data type transforms</h1>
                    <div>
                        {canCreateTransform ? (
                            <Link
                                to="/data-type-transform/create"
                                className="inline-block btn-cmd align-middle"
                            >
                                <Icon.Plus />
                            </Link>
                        ) : null}
                    </div>
                </div>
            </div>
            {transforms.length === 0 ? (
                <DataTypeTransformsEmpty
                    canCreateTransform={canCreateTransform}
                    className="px-4 pt-2"
                />
            ) : (
                <DataTypeTransformsContent
                    transforms={transforms}
                    canModifyTransforms={canModifyTransforms}
                />
            )}
        </div>
    );
}

interface DataTypeTransformsEmptyProps extends ComponentProps<"div"> {
    canCreateTransform: boolean;
}
function DataTypeTransformsEmpty({
    canCreateTransform,
    ...props
}: DataTypeTransformsEmptyProps) {
    return canCreateTransform ? (
        <div {...props}>
            Create a data type transform by clicking the{" "}
            <Icon.Plus className="inline" /> above
        </div>
    ) : (
        <div {...props}>No transforms</div>
    );
}

interface DataTypeTransformsContentProps {
    transforms: DataTypeTransform[];
    canModifyTransforms: boolean;
}
function DataTypeTransformsContent({
    transforms,
    canModifyTransforms,
}: DataTypeTransformsContentProps) {
    const { data: data_types } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });

    return (
        <table className="table-std">
            <tbody>
                {transforms.map((transform) => (
                    <DataTypeTransformItem
                        key={transform.Id.toString()}
                        transform={transform}
                        dataTypes={data_types}
                        canModifyTransforms={canModifyTransforms}
                    />
                ))}
            </tbody>
        </table>
    );
}

interface DataTypeTransformItemProps {
    transform: DataTypeTransform;
    dataTypes: DataType[];
    canModifyTransforms: boolean;
}
function DataTypeTransformItem({
    transform,
    dataTypes,
    canModifyTransforms,
}: DataTypeTransformItemProps) {
    const source_idx = dataTypes.findIndex(
        (type) => type.Id === transform.Source,
    );
    if (source_idx < 0) {
        console.error("invalid transform source");
    }
    const destination_idx = dataTypes.findIndex(
        (type) => type.Id === transform.Destination,
    );
    if (source_idx < 0) {
        console.error("invalid transform destination");
    }

    const source = dataTypes[source_idx];
    const destination = dataTypes[destination_idx];
    return (
        <tr>
            <td className="whitespace-nowrap w-0">{transform.Label}</td>
            <td>
                <ActiveBadge
                    active={transform.Active}
                    className="inline align-middle"
                />
            </td>
            <td>
                <div className="flex gap-2 items-center">
                    <span className="whitespace-nowrap">{source.Label}</span>
                    <Icon.ArrowRight className="inline" />
                    <span className="whitespace-nowrap">
                        {destination.Label}
                    </span>
                </div>
            </td>
            <td>
                <div className="flex gap-1 items-center">
                    <Link
                        to={`/data-type-transform/${uuidToString(transform.Id)}`}
                        className="btn-cmd"
                    >
                        <Icon.Eye />
                    </Link>
                    {canModifyTransforms && (
                        <Link
                            to={`/data-type-transform/${uuidToString(transform.Id)}/edit`}
                            className="btn-cmd"
                        >
                            <Icon.Pen />
                        </Link>
                    )}
                </div>
            </td>
        </tr>
    );
}
