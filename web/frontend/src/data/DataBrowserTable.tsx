import {
    LABEL_WEB_CLIENT,
    MouseButton,
    QUERY_KEY_DATA_PREVIEW,
    timestampToString,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import {
    typeIsNumeric,
    typeToString,
    valueToString,
} from "@/components/Property";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import {
    DataCreatorTypeTransform,
    DataCreatorTypeUser,
    DataSchemaCardinalityMultiple,
    DataSchemaCardinalitySingle,
    DataSourceCardinalityMultiple,
    DataSourceCardinalitySingle,
    DataStorageFiles,
    DataStorageTable,
    UserOriginDirect,
    UserOriginWebClient,
    type DataCreator,
    type DataCreatorTransformJson,
    type DataCreatorUserJson,
    type DataOriginRx,
    type DataScanRecord,
    type DataSource,
    type DataStorage,
    type DataType,
    type DataTypeTransformCmdRx,
    type DataTypeTransformRx,
    type DataValuesPreviewTable,
    type DataValuesPreviewTableMultiple,
    type Project,
    type Property,
    type PropertyType,
    type SchemaFieldValues,
    type SourceFileInfo,
    type User,
} from "@/types";
import {
    flip,
    offset,
    shift,
    useDismiss,
    useFloating,
    useInteractions,
} from "@floating-ui/react";
import { noop, useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import {
    createColumnHelper,
    flexRender,
    tableFeatures,
    useTable,
    columnVisibilityFeature,
    rowSelectionFeature,
    type CellContext,
    type ColumnDef,
    type Row,
    type Table,
} from "@tanstack/react-table";
import classNames from "classnames";
import {
    Suspense,
    useMemo,
    useState,
    type ComponentProps,
    type MouseEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { data, Link } from "react-router";
import { toast } from "sonner";
import { NIL, type UUIDTypes } from "uuid";

interface DataBrowserTableMeta {
    dataTypes: DataType[];
    users: User[];
    origins: DataOriginRx[];
    parents: Map<UUIDTypes, UUIDTypes>;
    transforms: DataTypeTransformRx[];
    transformCmds: DataTypeTransformCmdRx[];
}
type DataBroswerColumnMeta = {
    property?: {
        key: string;
        kind: DataScanRecord["Properties"][number]["Type"];
    };
    headerClassName?: string;
    cellClassName?: string;
};

const dataTableFeatures = tableFeatures({
    columnVisibilityFeature,
    rowSelectionFeature,
    tableMeta: {} as DataBrowserTableMeta,
    columnMeta: {} as DataBroswerColumnMeta,
});

function useTableData(
    data: DataScanRecord[],
    dataFilter: UUIDTypes[] | null,
    propertyInfo: {
        _id: string;
        key: string;
        kind: PropertyType;
    }[],
    relations: { [key: string]: UUIDTypes[] },
    types: DataType[],
    origins: DataOriginRx[],
    users: User[],
    transforms: DataTypeTransformRx[],
    transformCmds: DataTypeTransformCmdRx[],
) {
    async function downloadSelected(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        const data = table.getSelectedRowIds();
        await dataService
            .downloadDataMultiple(data)
            .then((blob) => {
                const url = URL.createObjectURL(blob);
                const a = document.createElement("a");
                a.href = url;
                a.download = "data.zip";
                a.click();

                URL.revokeObjectURL(url);
            })
            .catch((err) => {
                console.error(err);
                toast.error("Could not download data");
            });
    }

    const colHelper = createColumnHelper<
        typeof dataTableFeatures,
        DataScanRecord
    >();
    const colSelect = colHelper.group({
        id: "select",
        header: ({ table }) => {
            const selectionCount = table.getSelectedRowIds().length;
            return (
                <button
                    type="button"
                    title={`Download ${selectionCount} selected`}
                    className={classNames({
                        "btn-cmd": true,
                        invisible: !table.getIsSomeRowsSelected(),
                    })}
                    onMouseDown={downloadSelected}
                >
                    <Icon.Download />
                </button>
            );
        },
        columns: colHelper.columns([
            colHelper.display({
                id: "select",
                header: ({ table }) => (
                    <input
                        type="checkbox"
                        checked={table.getIsAllRowsSelected()}
                        ref={(el) => {
                            if (el) {
                                el.indeterminate =
                                    table.getIsSomeRowsSelected() &&
                                    !table.getIsAllRowsSelected();
                            }
                        }}
                        onChange={table.getToggleAllRowsSelectedHandler()}
                    />
                ),
                cell: ({ row }) => (
                    <input
                        type="checkbox"
                        checked={row.getIsSelected()}
                        onChange={row.getToggleSelectedHandler()}
                    />
                ),
                enableHiding: false,
                meta: {
                    headerClassName: "text-center",
                    cellClassName: "text-center",
                },
            }),
        ]),
    });
    const colDataType = colHelper.accessor("Data.Type", {
        header: "Type",
        cell: ({ getValue, table }) => {
            const typeId = getValue();
            const dataTypes = table.options.meta!.dataTypes as DataType[];
            const dtype = dataTypes.find((dtype) => dtype.Id === typeId);
            if (!dtype) {
                throw new Error("invalid data type");
            }

            return (
                <Link
                    to={`/data-type/${dtype.Id}`}
                    title={dtype.Description}
                    className="hover:underline"
                >
                    {dtype.Label}
                </Link>
            );
        },
    });
    const colCreator = colHelper.accessor("Creator", {
        header: "Creator",
        cell: ({ getValue, table }) => {
            const creator = getValue() as DataCreator;
            switch (creator._type) {
                case DataCreatorTypeUser:
                    const uCreator = creator as DataCreatorUserJson;
                    const user = table.options.meta!.users.find(
                        (user: User) => uCreator.id === user.Id,
                    );
                    if (!user) {
                        console.error(`invalid user ${uCreator.id}`);
                        throw new Error("invalid user creator");
                    }

                    return (
                        <div className="flex gap-2 items-center">
                            <Icon.User
                                className="inline-block text-xs"
                                title="Created by user"
                            />
                            <div className="inline-flex gap-2 items-center">
                                <Link
                                    to={`/user/${user.Id}`}
                                    className="hover:underline"
                                >
                                    {user.Name || user.Email}
                                </Link>
                                <span>
                                    <a
                                        href={`mailto:${user.Email}`}
                                        target="_blank"
                                        title={user.Email}
                                        className="invisible group-hover:visible"
                                    >
                                        <Icon.Mail />
                                    </a>
                                </span>
                            </div>
                        </div>
                    );
                case DataCreatorTypeTransform:
                    const tCreator = creator as DataCreatorTransformJson;
                    const transform = table.options.meta!.transforms.find(
                        (transform) => transform.Id === tCreator.id,
                    );
                    if (!transform) {
                        console.error(`invalid transform ${tCreator.id}`);
                        throw new Error("invalid transform creator");
                    }
                    const cmd = table.options.meta!.transformCmds.find(
                        (cmd) =>
                            cmd.Id === tCreator.id &&
                            cmd.Revision === tCreator.revision,
                    );
                    if (!cmd) {
                        console.error(`invalid transform cmd ${tCreator}`);
                        throw new Error("invalid transform command");
                    }

                    return (
                        <div className="flex gap-2 items-center">
                            <Icon.Function
                                className="inline-block text-xs"
                                title="Created by transform"
                            />
                            <Link
                                to={`/data-type-transform/${transform.Id}`}
                                title={transform.Description ?? ""}
                                className="hover:underline"
                            >
                                {transform.Label}
                            </Link>
                        </div>
                    );
            }
        },
    });
    const colOrigin = colHelper.accessor("Creator", {
        id: "origin",
        header: "Origin",
        cell: ({ getValue, table }) => {
            const creator = getValue();
            if (!creator) {
                throw new Error("data creator is undefined");
            }

            switch (creator._type) {
                case DataCreatorTypeTransform:
                    return (
                        <span className="inline-block w-full text-secondary text-center">
                            -
                        </span>
                    );
                case DataCreatorTypeUser:
                    const uCreator = creator as DataCreatorUserJson;
                    const origins: DataOriginRx[] = table.options.meta!.origins;
                    switch (uCreator.originType) {
                        case UserOriginWebClient:
                            if (uCreator.origin === NIL) {
                                return (
                                    <span className="text-secondary">
                                        ({LABEL_WEB_CLIENT})
                                    </span>
                                );
                            } else {
                                const origin = origins.find(
                                    (origin) => origin.Id === uCreator.origin,
                                );
                                if (origin === undefined) {
                                    throw new Error("invalid origin");
                                }

                                return (
                                    <>
                                        <Link
                                            to={`/data-origin/${origin.Id}`}
                                            title={origin.Description}
                                            className="hover:underline"
                                        >
                                            {origin.Label}
                                        </Link>{" "}
                                        <span title="created via web client">
                                            *
                                        </span>
                                    </>
                                );
                            }
                        case UserOriginDirect:
                            const origin = origins.find(
                                (origin) => origin.Id === uCreator.origin,
                            );
                            if (origin === undefined) {
                                throw new Error("invalid origin");
                            }

                            return origin.Label;

                        default:
                            throw new Error(
                                `invalid user data origin type ${uCreator.originType}`,
                            );
                    }

                default:
                    throw new Error(
                        `unknown data creator type ${creator._type}`,
                    );
            }
        },
    });
    const colTimestamp = colHelper.accessor("Data.Timestamp", {
        header: "Timestamp",
        cell: (cell) => timestampToString(cell.getValue()),
    });
    const colProperties = colHelper.group({
        id: "properties",
        header: "Properties",
        columns: colHelper.columns(
            propertyInfo.map((property) => {
                return colHelper.accessor(
                    (data) => {
                        return data.Properties?.find(
                            (prop) =>
                                prop.Key === property.key &&
                                prop.Type === property.kind,
                        );
                    },
                    {
                        id: `property.${property.key}.${property.kind}`,
                        cell: (cell) => {
                            const property = cell.getValue() as Property;
                            if (!property) {
                                return (
                                    <span className="inline-block w-full text-secondary text-center">
                                        -
                                    </span>
                                );
                            }
                            const value = valueToString(property);
                            if (typeIsNumeric(property.Type)) {
                                return <span>{value}</span>;
                            } else {
                                return <span>{value}</span>;
                            }
                        },
                        header: ({ column }) => {
                            return (
                                <div
                                    className="group flex gap-2 items-baseline"
                                    title={typeToString(property.kind)}
                                >
                                    <span>{property.key}</span>
                                    <span className="invisible group-hover:visible text-xs">
                                        <button
                                            type="button"
                                            className="btn-cmd"
                                            title="Hide column"
                                            onMouseDown={(e) => {
                                                if (
                                                    e.button !==
                                                    MouseButton.Primary
                                                ) {
                                                    return;
                                                }
                                                column.toggleVisibility();
                                            }}
                                        >
                                            <Icon.Close />
                                        </button>
                                    </span>
                                </div>
                            );
                        },
                        meta: {
                            property,
                        },
                    },
                );
            }),
        ),
    });
    const colActions = colHelper.display({
        id: "actions",
        cell: (cell) => <DataRowActions cell={cell} />,
        enableHiding: false,
    });
    const columns = useMemo<
        Array<ColumnDef<typeof dataTableFeatures, DataScanRecord>>
    >(
        () =>
            colHelper.columns([
                colSelect,
                colDataType,
                colCreator,
                colOrigin,
                colTimestamp,
                colProperties,
                colActions,
            ]),
        [],
    );

    const parents = new Map<UUIDTypes, UUIDTypes>();
    for (const parent in relations) {
        const children = relations[parent]!;
        for (const child of children) {
            parents.set(child, parent);
        }
    }

    const filteredData = useMemo(
        () =>
            data.filter((data) => {
                if (dataFilter === null) {
                    return true;
                }

                return dataFilter.includes(data.Data.Id);
            }),
        [data, dataFilter],
    );

    const table = useTable({
        key: "data-browser-table",
        features: dataTableFeatures,
        columns,
        data: filteredData,
        getRowId: (data) => uuidToString(data.Data.Id),
        meta: {
            dataTypes: types,
            users,
            origins,
            parents,
            transforms,
            transformCmds,
        },
    });

    return table;
}
type useTableDataApi = ReturnType<typeof useTableData>;

interface DataBroswerTableViewProps extends ComponentProps<"div"> {
    data: DataScanRecord[];
    relations: { [key: string]: UUIDTypes[] };
    dataTypes: DataType[];
    origins: DataOriginRx[];
    users: User[];
    transforms: DataTypeTransformRx[];
    transformCmds: DataTypeTransformCmdRx[];
    projects: Project[];
    filter: UUIDTypes[] | null;
}
export default function ({
    data,
    relations,
    dataTypes,
    origins,
    users,
    transforms,
    transformCmds,
    projects,
    filter,
    ...props
}: DataBroswerTableViewProps) {
    const propertiesAll = data.flatMap((datum) =>
        datum.Properties
            ? datum.Properties.map((property) => {
                  return {
                      _id: `${property.Key}.${property.Type}`,
                      key: property.Key,
                      kind: property.Type,
                  };
              })
            : [],
    );
    const propertyInfo = [
        ...new Map(
            propertiesAll.map((property) => [property._id, property]),
        ).values(),
    ];
    propertyInfo.sort((a, b) => {
        if (a._id < b._id) {
            return -1;
        }
        if (b._id < a._id) {
            return 1;
        }
        throw new Error("property set was not unique");
    });

    const table = useTableData(
        data,
        filter,
        propertyInfo,
        relations,
        dataTypes,
        origins,
        users,
        transforms,
        transformCmds,
    );

    if (!filter) {
        return <DataBrowserTable data={data} table={table} {...props} />;
    }
    if (filter.length == 0) {
        const rowsSelectedCount = table.getSelectedRowIds().length;
        return <DataBrowserFilterEmpty rowsSelectedCount={rowsSelectedCount} />;
    }

    const filteredData = data.filter((data) => filter.includes(data.Data.Id));
    const selectedRows = table.getSelectedRowIds();
    const selectedExcludedData = selectedRows.filter(
        (id) => !filter.includes(id),
    ).length;
    return (
        <div {...props}>
            <div className="flex gap-4 text-sm px-4 pb-2">
                <div>
                    Filtered {filteredData.length} of {data.length} data records
                </div>
                {selectedExcludedData > 0 && (
                    <div className="text-secondary">
                        {selectedExcludedData} of {selectedRows.length} selected
                        rows hidden
                    </div>
                )}
            </div>
            <DataBrowserTable table={table} data={filteredData} />
        </div>
    );
}

interface DataBrowserFilterEmptyProps {
    rowsSelectedCount: number;
}
function DataBrowserFilterEmpty({
    rowsSelectedCount,
}: DataBrowserFilterEmptyProps) {
    return (
        <div>
            <div className="pt-2 px-4 text-lg">No data match your query</div>
            {rowsSelectedCount > 0 && (
                <div className="pt-2 px-4 text-secondary">
                    ({rowsSelectedCount} selected rows hidden)
                </div>
            )}
        </div>
    );
}

interface DataBrowserTableProps extends ComponentProps<"div"> {
    data: DataScanRecord[];
    table: useTableDataApi;
}

function DataBrowserTable({ table, data, ...props }: DataBrowserTableProps) {
    return (
        <div {...props}>
            <DataBrowserTableColumnSelector
                table={table}
                className="px-4 pb-2"
            />
            <div className="w-full overflow-x-scroll">
                <DataBrowserTableInner table={table} data={data} />
            </div>
        </div>
    );
}

interface DataRowActionsProps {
    cell: CellContext<typeof dataTableFeatures, DataScanRecord>;
}
function DataRowActions({ cell }: DataRowActionsProps) {
    const dataId = cell.row.original.Data.Id;
    const dataType: DataType | undefined =
        cell.table.options.meta!.dataTypes.find(
            (dtype) => dtype.Id === cell.row.original.Data.Type,
        );
    if (!dataType) {
        throw new Error("invalid data type");
    }

    const queryClient = useQueryClient();
    const [previewOpen, setPreviewOpen] = useState(false);
    const { refs, floatingStyles, context } = useFloating({
        placement: "right-start",
        open: previewOpen,
        onOpenChange: setPreviewOpen,
        middleware: [offset(4), flip(), shift()],
    });
    const dismissPreview = useDismiss(context);
    const { getReferenceProps, getFloatingProps } = useInteractions([
        dismissPreview,
    ]);

    async function fetchPreview() {
        queryClient.query({
            queryKey: [QUERY_KEY_DATA_PREVIEW, dataId],
            queryFn: async () =>
                await dataService.dataPreview(dataId).catch(noop),
        });
    }

    function openPreview(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        setPreviewOpen(true);
    }

    const download_params = new URLSearchParams();
    download_params.append("id", dataId.toString());
    const download_path = `/resource/data?${download_params}`;
    return (
        <div
            className={classNames({
                "flex gap-1": true,
                "invisible group-hover:visible": !previewOpen,
            })}
        >
            <div>
                {/* TODO: Check permissions */}
                <Link to={`/data/${dataId}`}>
                    <button
                        type="button"
                        className={
                            "p-0.5 rounded-sm transition-colors cursor-pointer \
                            bg-white hover:bg-gray-100 dark:bg-gray-700 dark:hover:bg-gray-800"
                        }
                        title="View data"
                    >
                        <Icon.Eye />
                    </button>
                </Link>
            </div>
            <div ref={refs.setReference} {...getReferenceProps()}>
                <button
                    type="button"
                    className={
                        "p-0.5 rounded-sm transition-colors cursor-pointer \
                        bg-white hover:bg-gray-100 dark:bg-gray-700 dark:hover:bg-gray-800"
                    }
                    title="Preview values"
                    onFocus={fetchPreview}
                    onMouseEnter={fetchPreview}
                    onMouseDown={openPreview}
                >
                    <Icon.MagnifyingGlass />
                </button>
            </div>
            <div>
                <a
                    href={download_path}
                    target="_blank"
                    title="Download"
                    className="inline-block p-0.5 rounded-sm transition-colors cursor-pointer
                                bg-white hover:bg-gray-100 dark:bg-gray-700 dark:hover:bg-gray-800"
                >
                    <Icon.Download />
                </a>
            </div>
            {previewOpen && (
                <div
                    ref={refs.setFloating}
                    style={floatingStyles}
                    {...getFloatingProps}
                >
                    <DataPreview
                        data_id={dataId}
                        storage={dataType.Storage}
                        setPreviewOpen={setPreviewOpen}
                    />
                </div>
            )}
        </div>
    );
}

interface ProjectDataTablePropertySelectorProps extends ComponentProps<"div"> {
    table: Table<typeof dataTableFeatures, DataScanRecord>;
}
function DataBrowserTableColumnSelector({
    table,
    ...props
}: ProjectDataTablePropertySelectorProps) {
    const [propertiesSelectOpen, setPropertiesSelectOpen] = useState(false);
    const { refs, floatingStyles, context } = useFloating({
        placement: "bottom-start",
        open: propertiesSelectOpen,
        onOpenChange: setPropertiesSelectOpen,
    });
    const dismiss = useDismiss(context);
    const { getReferenceProps, getFloatingProps } = useInteractions([dismiss]);

    function openPropertiesSelector(e: MouseEvent<HTMLDivElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        setPropertiesSelectOpen(true);
    }

    const propertyColumns = table.getColumn("properties")!.getLeafColumns();
    const allPropertiesVisible = propertyColumns.every((column) =>
        column.getIsVisible(),
    );
    const somePropertiesVisible = propertyColumns.some((column) =>
        column.getIsVisible(),
    );

    const toggleAllProperties = (visible: boolean) => {
        table.setColumnVisibility((old) => ({
            ...old,
            ...Object.fromEntries(
                propertyColumns.map((column) => [column.id, visible]),
            ),
        }));
    };

    return (
        <div {...props}>
            <form>
                <div className="flex gap-2">
                    {table
                        .getAllColumns()
                        .filter((column) => column.id !== "properties")
                        .map((column) => {
                            if (!column.getCanHide()) {
                                return null;
                            }
                            return (
                                <div key={column.id}>
                                    <label className="flex gap-1">
                                        <input
                                            type="checkbox"
                                            checked={column.getIsVisible()}
                                            onChange={column.getToggleVisibilityHandler()}
                                        />
                                        <div>
                                            <span>{column.id}</span>
                                        </div>
                                    </label>
                                </div>
                            );
                        })}
                </div>
                <div
                    ref={refs.setReference}
                    className="flex gap-2"
                    onMouseDown={openPropertiesSelector}
                    {...getReferenceProps()}
                >
                    <span className="font-bold pr-2">Properties</span>
                    <ul className="flex gap-2">
                        {table
                            .getColumn("properties")!
                            .getLeafColumns()
                            .filter((column) => !column.getIsVisible())
                            .map((column) => {
                                const property =
                                    column.columnDef.meta!.property;
                                return (
                                    <li key={column.id}>
                                        <div
                                            className={
                                                "inline-flex gap-1 items-center justify-center text-sm leading-none \
                                                rounded-full px-2 pr-1 py-0.5 border dark:border-transparent dark:bg-primary-600"
                                            }
                                            title={typeToString(property!.kind)}
                                        >
                                            <span>{property!.key}</span>
                                            <span>
                                                <button
                                                    type="button"
                                                    className={
                                                        "rounded-full aspect-square bg-primary-300 hover:bg-primary-400 \
                                                        dark:bg-primary-700 dark:hover:bg-primary-800 p-0.5 cursor-pointer"
                                                    }
                                                    onMouseDown={(e) => {
                                                        if (
                                                            e.button !==
                                                            MouseButton.Primary
                                                        ) {
                                                            return;
                                                        }
                                                        e.stopPropagation();

                                                        column.toggleVisibility();
                                                    }}
                                                >
                                                    <Icon.Plus />
                                                </button>
                                            </span>
                                        </div>
                                    </li>
                                );
                            })}
                    </ul>
                    {propertiesSelectOpen && (
                        <div
                            ref={refs.setFloating}
                            style={floatingStyles}
                            className="px-4 py-2 bg-white dark:bg-gray-700 border rounded shadow"
                            {...getFloatingProps}
                        >
                            <div>
                                <label className="flex gap-1">
                                    <input
                                        type="checkbox"
                                        checked={allPropertiesVisible}
                                        ref={(el) => {
                                            if (el)
                                                el.indeterminate =
                                                    somePropertiesVisible &&
                                                    !allPropertiesVisible;
                                        }}
                                        onChange={(e) =>
                                            toggleAllProperties(
                                                e.target.checked,
                                            )
                                        }
                                    />
                                    <div>All</div>
                                </label>
                                <hr />
                            </div>
                            {table
                                .getColumn("properties")!
                                .columns.map((column) => {
                                    const property =
                                        column.columnDef.meta!.property;
                                    return (
                                        <div key={column.id}>
                                            <label className="flex gap-1">
                                                <input
                                                    type="checkbox"
                                                    checked={column.getIsVisible()}
                                                    disabled={
                                                        !column.getCanHide()
                                                    }
                                                    onChange={column.getToggleVisibilityHandler()}
                                                />
                                                <div>
                                                    <span>{property!.key}</span>
                                                    <span className="pl-1 text-secondary">
                                                        (
                                                        {typeToString(
                                                            property!.kind,
                                                        )}
                                                        )
                                                    </span>
                                                </div>
                                            </label>
                                        </div>
                                    );
                                })}
                        </div>
                    )}
                </div>
            </form>
        </div>
    );
}

interface ProjectDataTableInnerProps {
    table: Table<typeof dataTableFeatures, DataScanRecord>;
    data: DataScanRecord[];
}
function DataBrowserTableInner({ table, data }: ProjectDataTableInnerProps) {
    return (
        <table className="table-data">
            <thead className="[&_th]:bg-gray-200 dark:[&_th]:bg-gray-700">
                {table.getHeaderGroups().map((headerGroup) => {
                    return (
                        <tr key={headerGroup.id}>
                            {headerGroup.headers.map((header) => {
                                const className =
                                    header.column.columnDef.meta
                                        ?.headerClassName ?? "";
                                return (
                                    <th
                                        key={header.id}
                                        colSpan={header.colSpan}
                                        className={className}
                                    >
                                        {header.isPlaceholder
                                            ? null
                                            : flexRender(
                                                  header.column.columnDef
                                                      .header,
                                                  header.getContext(),
                                              )}
                                    </th>
                                );
                            })}
                        </tr>
                    );
                })}
            </thead>
            <tbody>
                {table.getRowModel().rows.map((row) => {
                    const parent_id = table.options.meta!.parents.get(
                        row.original.Data.Id,
                    );
                    let parent = undefined;
                    if (parent_id !== undefined) {
                        parent = data.find(
                            (datum) => datum.Data.Id === parent_id,
                        );
                        if (parent === undefined) {
                            throw new Error(`invalid parent ${parent_id}`);
                        }
                    }
                    return (
                        <DataBrowserRow
                            key={row.id}
                            row={row}
                            parent={parent}
                            className="group"
                        />
                    );
                })}
            </tbody>
        </table>
    );
}

interface DataBrowserRowProps extends ComponentProps<"tr"> {
    row: Row<typeof dataTableFeatures, DataScanRecord>;
    parent?: DataScanRecord;
}
function DataBrowserRow({
    row,
    parent,
    className,
    ...props
}: DataBrowserRowProps) {
    const data = row.original;
    return (
        <tr
            id={`data-${data.Data.Id}`}
            data-id={data.Data.Id}
            className={`group hover:bg-primary-800 ${className}`}
            {...props}
        >
            {row.getVisibleCells().map((cell) => {
                const className =
                    cell.column.columnDef.meta?.cellClassName ?? "";
                return (
                    <td key={cell.id} className={`select-all ${className}`}>
                        {flexRender(
                            cell.column.columnDef.cell,
                            cell.getContext(),
                        )}
                    </td>
                );
            })}
        </tr>
    );
}

interface DataPreviewProps {
    data_id: UUIDTypes;
    storage: DataStorage;
    setPreviewOpen: React.Dispatch<React.SetStateAction<boolean>>;
}
function DataPreview({ data_id, storage, setPreviewOpen }: DataPreviewProps) {
    return (
        <ErrorBoundary FallbackComponent={DataPreviewError}>
            <Suspense fallback={<Loading className="px-4 pt-4" />}>
                <DataPreviewInner
                    data_id={data_id}
                    storage={storage}
                    setPreviewOpen={setPreviewOpen}
                />
            </Suspense>
        </ErrorBoundary>
    );
}

function DataPreviewError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title="Could not load data preview"
        />
    );
}

interface DataPreviewInnerProps {
    data_id: UUIDTypes;
    storage: DataStorage;
    setPreviewOpen: React.Dispatch<React.SetStateAction<boolean>>;
}
function DataPreviewInner({ data_id }: DataPreviewInnerProps) {
    const { data: preview } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_PREVIEW, data_id],
        queryFn: async () => await dataService.dataPreview(data_id),
    });

    let previewComponent;
    switch (preview.Storage) {
        case DataStorageFiles:
            previewComponent = (
                <DataPreviewFiles data={data_id} sources={preview.Preview} />
            );
            break;
        case DataStorageTable:
            const values = preview.Preview as DataValuesPreviewTable;
            switch (values.Cardinality) {
                case DataSchemaCardinalitySingle:
                    previewComponent = (
                        <DataPreviewTableSingle fields={values.Values} />
                    );
                    break;
                case DataSchemaCardinalityMultiple:
                    previewComponent = (
                        <DataPreviewTableMultiple preview={values.Values} />
                    );
                    break;
            }
            break;
    }

    return (
        <div
            className={
                "bg-white dark:bg-syre-gray-900 border-2 border-secondary-700 \
                    dark:border-secondary-400 rounded"
            }
        >
            {previewComponent}
        </div>
    );
}

interface DataPreviewFilesProps {
    data: UUIDTypes;
    sources: DataSource[];
}
function DataPreviewFiles({ data, sources }: DataPreviewFilesProps) {
    function downloadUrl(source: string, index?: number): string {
        const params = new URLSearchParams();
        params.append("data", uuidToString(data));
        params.append("source", source);
        if (index !== undefined) {
            params.append("index", index.toString());
        }

        return `/resource/data/source?${params}`;
    }

    return (
        <ul className="overflow-hidden scroll-auto">
            {sources.map((source) => {
                switch (source.Cardinality) {
                    case DataSourceCardinalitySingle:
                        return (
                            <li
                                key={source.Label}
                                className="px-2 group/source"
                            >
                                <div className="flex gap-2">
                                    <div>{source.Label}</div>
                                    <div className="invisible group-hover/source:visible">
                                        <a href={downloadUrl(source.Label)}>
                                            <button
                                                type="button"
                                                className="btn-cmd align-middle"
                                            >
                                                <Icon.Download />
                                            </button>
                                        </a>
                                    </div>
                                </div>
                            </li>
                        );
                    case DataSourceCardinalityMultiple:
                        const srcs = source.Source as SourceFileInfo[];
                        srcs.sort((src, other) => src.Index - other.Index);
                        return (
                            <li key={source.Label} className="px-2">
                                <div className="flex gap-2 group/source">
                                    <div>{source.Label}</div>
                                    <div className="invisible group-hover/source:visible">
                                        <a href={downloadUrl(source.Label)}>
                                            <button
                                                type="button"
                                                className="btn-cmd align-middle"
                                            >
                                                <Icon.Download />
                                            </button>
                                        </a>
                                    </div>
                                </div>
                                <ol className="list-decimal list-inside">
                                    {srcs.map((src) => {
                                        return (
                                            <li
                                                key={src.Index.toString()}
                                                className="px-2 group/source-item"
                                            >
                                                <div className="inline-flex gap-2">
                                                    <div>{src.Label}</div>
                                                    <div className="invisible group-hover/source-item:visible">
                                                        <a
                                                            href={downloadUrl(
                                                                source.Label,
                                                                src.Index,
                                                            )}
                                                        >
                                                            <button
                                                                type="button"
                                                                className="btn-cmd align-middle"
                                                            >
                                                                <Icon.Download />
                                                            </button>
                                                        </a>
                                                    </div>
                                                </div>
                                            </li>
                                        );
                                    })}
                                </ol>
                            </li>
                        );
                }
            })}
        </ul>
    );
}

interface DataPreviewTableSingleProps {
    fields: SchemaFieldValues[];
}
function DataPreviewTableSingle({ fields }: DataPreviewTableSingleProps) {
    return (
        <div className="overflow-hidden scroll-auto">
            <table>
                <tbody>
                    {fields.map((field) => {
                        return (
                            <tr key={field.Label}>
                                <th>{field.Label}</th>
                                <td>{field.DType}</td>
                                <td>{field.Values}</td>
                            </tr>
                        );
                    })}
                </tbody>
            </table>
        </div>
    );
}

interface DataPreviewTableMultipleProps {
    preview: DataValuesPreviewTableMultiple;
}
function DataPreviewTableMultiple({ preview }: DataPreviewTableMultipleProps) {
    const fields = preview.Values;
    fields.sort((field, other) => field.Label.localeCompare(other.Label));
    const values = new Array(preview.RecordCount);
    for (let idx = 0; idx < preview.RecordCount; idx++) {
        values[idx] = new Array(fields.length);
        for (const [fdx, field] of fields.entries()) {
            values[idx][fdx] = field.Values[fdx];
        }
    }

    return (
        <div>
            <div className="overflow-hidden scroll-auto">
                <table>
                    <thead>
                        <tr>
                            <th></th>
                            {fields.map((field) => (
                                <th key={field.Label}>{field.Label}</th>
                            ))}
                        </tr>
                        <tr>
                            <th></th>
                            {fields.map((field) => (
                                <th key={field.Label}>{field.DType}</th>
                            ))}
                        </tr>
                    </thead>
                    <tbody>
                        {values.map((rx: any[], idx) => {
                            return (
                                <tr key={idx.toString()}>
                                    <th>{idx + 1}</th>
                                    {rx.map((value, jdx) => {
                                        return <td key={jdx}>{value}</td>;
                                    })}
                                </tr>
                            );
                        })}
                    </tbody>
                </table>
            </div>
            <div className="p-2">{preview.RecordCount} rows total</div>
        </div>
    );
}
