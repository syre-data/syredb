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
    DATA_ORIGIN_WEB_CLIENT_LABEL,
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
    type DataPermission,
    type DataSource,
    type DataStorage,
    type DataType,
    type DataTypeTransformCmdRx,
    type DataTypeTransformRx,
    type DataValuesPreviewTable,
    type DataValuesPreviewTableMultiple,
    type ProjectData,
    type PropertyType,
    type SchemaFieldValues,
    type SourceFileInfo,
    type User,
} from "@/types";
import {
    FloatingFocusManager,
    FloatingPortal,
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
import { Link } from "react-router";
import { toast } from "sonner";
import type { UUIDTypes } from "uuid";

interface ProjectDataTableMeta {
    projectId: UUIDTypes;
    data: ProjectData[];
    dataTypes: DataType[];
    users: User[];
    origins: DataOriginRx[];
    children: { [key: string]: UUIDTypes[] };
    parents: Map<UUIDTypes, UUIDTypes>;
    navigateToData: (id: UUIDTypes) => void;
    highlightedDataId: UUIDTypes | null;
    transforms: DataTypeTransformRx[];
    transformCmds: DataTypeTransformCmdRx[];
}
type ProjectDataColumnMeta = {
    label?: string;
    property?: {
        key: string;
        kind: ProjectData["Properties"][number]["Type"];
    };
    headerClassName?: string;
    cellClassName?: string;
};

const dataTableFeatures = tableFeatures({
    columnVisibilityFeature,
    rowSelectionFeature,
    tableMeta: {} as ProjectDataTableMeta,
    columnMeta: {} as ProjectDataColumnMeta,
});

function useTableData(
    projectId: UUIDTypes,
    data: ProjectData[],
    dataFilter: UUIDTypes[] | null,
    propertyInfo: {
        _id: string;
        key: string;
        kind: PropertyType;
    }[],
    children: { [key: string]: UUIDTypes[] },
    types: DataType[],
    origins: DataOriginRx[],
    users: User[],
    userDataPermissions: { [key: string]: DataPermission[] },
    navigateToData: (id: UUIDTypes) => void,
    highlightedDataId: UUIDTypes | null,
    transforms: DataTypeTransformRx[],
    transformCmds: DataTypeTransformCmdRx[],
) {
    async function downloadSelected(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        const data = table.getSelectedRowIds();
        await dataService
            .downloadProjectData(projectId, data)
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
        ProjectData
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
    const colDataType = colHelper.accessor("Type", {
        header: "Type",
        cell: ({ getValue, table }) => {
            const typeId = getValue();
            const dataTypes = table.options.meta!.dataTypes as DataType[];
            const dtype = dataTypes.find((dtype) => dtype.Id === typeId);
            if (!dtype) {
                throw new Error("invalid data type");
            }

            return dtype.Label;
        },
        meta: {
            label: "Type",
        },
    });
    const colLabel = colHelper.accessor("Label", {
        header: "Label",
        meta: {
            label: "Label",
        },
    });
    const colCreator = colHelper.accessor("Creator", {
        id: "creator",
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

                    if (user.Name) {
                        return (
                            <div>
                                <Icon.User
                                    className="inline-block pr-2"
                                    title="Created by user"
                                />
                                <div className="inline-flex gap-2 items-center">
                                    <span>{user.Name}</span>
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
                    } else {
                        return (
                            <div className="flex gap-2 items-center">
                                <Icon.User
                                    className="inline-block pr-2"
                                    title="Created by user"
                                />
                                {user.Email}
                            </div>
                        );
                    }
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
                        <div>
                            <Icon.Function
                                className="inline-block pr-2 text-lg"
                                title="Created by transform"
                            />
                            {transform.Label}
                        </div>
                    );
            }
        },
        meta: {
            label: "Creator",
        },
    });
    const colOrigin = colHelper.accessor("Creator", {
        id: "origin",
        header: "Origin",
        cell: ({ getValue, table, row }) => {
            const creator = getValue();
            if (!creator) {
                return "";
            }

            switch (creator._type) {
                case DataCreatorTypeUser:
                    const uCreator = creator as DataCreatorUserJson;
                    const origins = table.options.meta!
                        .origins as DataOriginRx[];
                    const origin = origins.find(
                        (origin) => origin.Id === uCreator.origin,
                    )!;
                    const originLabel = (() => {
                        switch (uCreator.originType) {
                            case UserOriginDirect:
                                return origin.Label;
                            case UserOriginWebClient:
                                if (
                                    origin.Label ===
                                    DATA_ORIGIN_WEB_CLIENT_LABEL
                                ) {
                                    return (
                                        <span className="text-secondary">
                                            ({LABEL_WEB_CLIENT})
                                        </span>
                                    );
                                }
                                return (
                                    <span title="created via the web client">
                                        {origin.Label} *
                                    </span>
                                );
                            default:
                                console.error(uCreator);
                                throw new Error("invalid user origin type");
                        }
                    })();
                    const userData = table.options.meta!.data;
                    const userDataById = new Map(
                        userData.map(
                            (item) => [uuidToString(item.Id), item] as const,
                        ),
                    );
                    const userChildrenByParent = table.options.meta!.children;
                    const userChildren = (
                        userChildrenByParent[uuidToString(row.original.Id)] ??
                        []
                    ).map((childId) => {
                        return userDataById.get(uuidToString(childId));
                    });
                    return (
                        <div className="flex gap-2 justify-between items-center">
                            <span>{originLabel}</span>
                            <DataLineagePopover
                                ancestors={[]}
                                children={userChildren}
                                dataTypes={table.options.meta!.dataTypes}
                                dataPermissions={userDataPermissions}
                                showAncestors={false}
                                onNavigate={navigateToData}
                            />
                        </div>
                    );
                case DataCreatorTypeTransform:
                    const data = table.options.meta!.data;
                    const childrenByParent = table.options.meta!.children;
                    const parents = table.options.meta!.parents;
                    const dataId = row.original.Id;
                    const parentId = parents.get(dataId);
                    const parent = data.find((item) => item.Id === parentId);
                    if (parentId !== undefined && parent === undefined) {
                        throw new Error(`invalid parent ${parentId}`);
                    }
                    const dataById = new Map(
                        data.map(
                            (item) => [uuidToString(item.Id), item] as const,
                        ),
                    );
                    const ancestors: ProjectData[] = [];
                    const visited = new Set([uuidToString(dataId)]);
                    let ancestorId = parentId;
                    while (ancestorId !== undefined) {
                        const ancestorKey = uuidToString(ancestorId);
                        if (visited.has(ancestorKey)) {
                            throw new Error(
                                `cycle in data lineage at ${ancestorId}`,
                            );
                        }
                        visited.add(ancestorKey);
                        const ancestorData = dataById.get(ancestorKey);
                        if (!ancestorData) {
                            throw new Error(`invalid ancestor ${ancestorId}`);
                        }
                        ancestors.push(ancestorData);
                        ancestorId = parents.get(ancestorId);
                    }
                    const children = (
                        childrenByParent[uuidToString(dataId)] ?? []
                    ).map((childId) => {
                        return dataById.get(uuidToString(childId));
                    });
                    return (
                        <div className="flex justify-between items-center">
                            <span
                                className={classNames("block", {
                                    "text-secondary": !parent?.Label,
                                })}
                            >
                                {parent?.Label || "(no label)"}
                            </span>
                            <DataLineagePopover
                                ancestors={ancestors}
                                children={children}
                                dataTypes={table.options.meta!.dataTypes}
                                dataPermissions={userDataPermissions}
                                onNavigate={navigateToData}
                            />
                        </div>
                    );
            }
        },
        meta: {
            label: "Origin",
        },
    });
    const colTimestamp = colHelper.accessor("Timestamp", {
        header: "Timestamp",
        cell: (cell) => timestampToString(cell.getValue()),
        meta: {
            label: "Timestamp",
        },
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
                            const property = cell.getValue();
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
        Array<ColumnDef<typeof dataTableFeatures, ProjectData>>
    >(
        () =>
            colHelper.columns([
                colSelect,
                colDataType,
                colLabel,
                colCreator,
                colOrigin,
                colTimestamp,
                colProperties,
                colActions,
            ]),
        [],
    );

    const parents = new Map<UUIDTypes, UUIDTypes>();
    for (const parent in children) {
        const childs = children[parent]!;
        for (const child of childs) {
            parents.set(child, parent);
        }
    }

    const filteredData = useMemo(
        () =>
            data.filter((data) => {
                if (dataFilter === null) {
                    return true;
                }

                return dataFilter.includes(data.Id);
            }),
        [data, dataFilter],
    );

    const table = useTable({
        key: "project-data-table",
        features: dataTableFeatures,
        columns,
        data: filteredData,
        getRowId: (data) => uuidToString(data.Id),
        meta: {
            projectId: projectId,
            data,
            dataTypes: types,
            users,
            origins,
            children,
            parents,
            navigateToData,
            highlightedDataId,
            transforms,
            transformCmds,
        },
    });

    return table;
}

interface DataLineagePopoverProps {
    ancestors: ProjectData[];
    children: (ProjectData | undefined)[];
    dataTypes: DataType[];
    dataPermissions: { [key: string]: DataPermission[] };
    showAncestors?: boolean;
    onNavigate: (id: UUIDTypes) => void;
}
function DataLineagePopover({
    ancestors,
    children,
    dataTypes,
    showAncestors = true,
    onNavigate,
}: DataLineagePopoverProps) {
    const [open, setOpen] = useState(false);
    const { refs, floatingStyles, context } = useFloating({
        placement: "bottom-end",
        open,
        onOpenChange: setOpen,
        middleware: [offset(4), flip(), shift()],
    });
    const dismiss = useDismiss(context);
    const { getReferenceProps, getFloatingProps } = useInteractions([dismiss]);

    function toggle(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }
        setOpen((current) => !current);
    }

    function navigateToRow(e: MouseEvent<HTMLButtonElement>, id: UUIDTypes) {
        if (e.button !== MouseButton.Primary) {
            return;
        }
        onNavigate(id);
        setOpen(false);
    }

    function renderItems(
        items: (ProjectData | undefined)[],
        emptyLabel: string,
    ) {
        if (items.length === 0) {
            return <li className="px-2 py-1 text-secondary">{emptyLabel}</li>;
        }

        return items
            .filter((item) => item !== undefined)
            .map((item) => {
                let label = item.Label;
                if (!label) {
                    const dataType = dataTypes.find(
                        (type) => type.Id === item.Type,
                    );
                    if (!dataType) {
                        throw new Error(`invalid data type ${item.Type}`);
                    }
                    label = `${dataType.Label} (${timestampToString(item.Timestamp)})`;
                }

                return (
                    <li key={uuidToString(item.Id)}>
                        <button
                            type="button"
                            className="w-full rounded px-2 py-1 text-left hover:bg-primary-100 dark:hover:bg-primary-800"
                            onClick={(e) => navigateToRow(e, item.Id)}
                        >
                            {label}
                        </button>
                    </li>
                );
            });
    }

    const childrenNotInProject = children.filter(
        (item) => item === undefined,
    ).length;
    const ancestorsNotInProject = ancestors.filter(
        (item) => item === undefined,
    ).length;

    return (
        <>
            <button
                ref={refs.setReference}
                type="button"
                className={classNames(
                    "btn-cmd invisible group-hover:visible group-focus-within:visible",
                    { visible: open },
                )}
                title="Lineage"
                aria-label="Show data lineage"
                aria-expanded={open}
                {...getReferenceProps()}
                onClick={toggle}
            >
                <Icon.Lineage />
            </button>
            {open && (
                <FloatingPortal>
                    <FloatingFocusManager context={context} modal={false}>
                        <div
                            ref={refs.setFloating}
                            style={floatingStyles}
                            role="dialog"
                            aria-label="Data lineage"
                            className="z-50 max-h-80 min-w-56 overflow-y-auto rounded border bg-white p-2 shadow-lg dark:bg-gray-800"
                            {...getFloatingProps()}
                        >
                            {showAncestors && (
                                <section>
                                    <h3 className="px-2 py-1 font-semibold">
                                        Ancestors
                                    </h3>
                                    <ul>
                                        {renderItems(ancestors, "No ancestors")}
                                        {ancestorsNotInProject > 0 && (
                                            <li className="px-2 py-1 text-secondary">
                                                ({ancestorsNotInProject}{" "}
                                                {ancestorsNotInProject === 1
                                                    ? "ancestor"
                                                    : "ancestors"}{" "}
                                                not in project)
                                            </li>
                                        )}
                                    </ul>
                                </section>
                            )}
                            <section className="mt-2">
                                <h3 className="px-2 py-1 font-semibold">
                                    Children
                                </h3>
                                <ul>
                                    {renderItems(children, "No children")}
                                    {childrenNotInProject > 0 && (
                                        <li className="px-2 py-1 text-secondary">
                                            ({childrenNotInProject}{" "}
                                            {childrenNotInProject === 1
                                                ? "child"
                                                : "children"}{" "}
                                            not in project)
                                        </li>
                                    )}
                                </ul>
                            </section>
                        </div>
                    </FloatingFocusManager>
                </FloatingPortal>
            )}
        </>
    );
}

type useTableDataApi = ReturnType<typeof useTableData>;

interface ProjectDataTableViewProps extends ComponentProps<"div"> {
    projectId: UUIDTypes;
    data: ProjectData[];
    relations: { [key: string]: UUIDTypes[] };
    types: DataType[];
    origins: DataOriginRx[];
    users: User[];
    transforms: DataTypeTransformRx[];
    transformCmds: DataTypeTransformCmdRx[];
    userDataPermissions: { [key: string]: DataPermission[] };
    filter: UUIDTypes[] | null;
    onNavigateToData: (id: UUIDTypes) => void;
    highlightedDataId: UUIDTypes | null;
}
export default function ({
    projectId,
    data,
    relations,
    types,
    origins,
    users,
    transforms,
    transformCmds,
    userDataPermissions,
    filter,
    onNavigateToData,
    highlightedDataId,
    ...props
}: ProjectDataTableViewProps) {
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
        projectId,
        data,
        filter,
        propertyInfo,
        relations,
        types,
        origins,
        users,
        userDataPermissions,
        onNavigateToData,
        highlightedDataId,
        transforms,
        transformCmds,
    );

    if (!filter) {
        return <ProjectDataTable data={data} table={table} {...props} />;
    }
    if (filter.length == 0) {
        const rowsSelectedCount = table.getSelectedRowIds().length;
        return <ProjectDataFilterEmpty rowsSelectedCount={rowsSelectedCount} />;
    }

    const filteredData = data.filter((data) => filter.includes(data.Id));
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
            <ProjectDataTable table={table} data={filteredData} />
        </div>
    );
}

interface ProjectDataFilterEmptyProps {
    rowsSelectedCount: number;
}
function ProjectDataFilterEmpty({
    rowsSelectedCount,
}: ProjectDataFilterEmptyProps) {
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

interface ProjectDataTableProps extends ComponentProps<"div"> {
    data: ProjectData[];
    table: useTableDataApi;
}

function ProjectDataTable({ table, data, ...props }: ProjectDataTableProps) {
    return (
        <div {...props}>
            <ProjectDataTableColumnSelector
                table={table}
                className="px-4 pb-2"
            />
            <div className="w-full overflow-x-scroll">
                <ProjectDataTableInner table={table} data={data} />
            </div>
        </div>
    );
}

interface DataRowActionsProps {
    cell: CellContext<typeof dataTableFeatures, ProjectData>;
}
function DataRowActions({ cell }: DataRowActionsProps) {
    const projectId = cell.table.options.meta!.projectId;
    const dataId = cell.row.original.Id;
    const dataType: DataType | undefined =
        cell.table.options.meta!.dataTypes.find(
            (dtype) => dtype.Id === cell.row.original.Type,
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

    const downloadParams = new URLSearchParams();
    downloadParams.append("id", dataId.toString());
    downloadParams.append("project", uuidToString(projectId));
    const downloadPath = `/resource/data?${downloadParams}`;
    return (
        <div
            className={classNames({
                "flex gap-1": true,
                "invisible group-hover:visible": !previewOpen,
            })}
        >
            <div>
                {/* TODO: Check permissions */}
                <Link to={`/data/${dataId}?project=${projectId}`}>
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
                    href={downloadPath}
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
    table: Table<typeof dataTableFeatures, ProjectData>;
}
function ProjectDataTableColumnSelector({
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
                        .filter((column) => {
                            return (
                                column.id !== "properties" &&
                                column.id !== "select"
                            );
                        })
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
                                            <span>
                                                {column.columnDef.meta!.label}
                                            </span>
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
                                                rounded-full px-2 pr-1 py-0.5 border dark:border-transparent dark:bg-primary-700"
                                            }
                                            title={typeToString(property!.kind)}
                                        >
                                            <span>{property!.key}</span>
                                            <span>
                                                <button
                                                    type="button"
                                                    className={
                                                        "rounded-full aspect-square bg-primary-300 hover:bg-primary-400 \
                                                        dark:bg-primary-800 dark:hover:bg-primary-900 p-0.5 cursor-pointer"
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
    table: Table<typeof dataTableFeatures, ProjectData>;
    data: ProjectData[];
}
function ProjectDataTableInner({ table, data }: ProjectDataTableInnerProps) {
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
                        row.original.Id,
                    );
                    let parent = undefined;
                    if (parent_id !== undefined) {
                        parent = data.find((datum) => datum.Id === parent_id);
                        if (parent === undefined) {
                            throw new Error(`invalid parent ${parent_id}`);
                        }
                    }
                    return (
                        <ProjectDataRow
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

interface ProjectDataRowProps extends ComponentProps<"tr"> {
    row: Row<typeof dataTableFeatures, ProjectData>;
    parent?: ProjectData;
}
function ProjectDataRow({
    row,
    parent,
    className,
    ...props
}: ProjectDataRowProps) {
    const data = row.original;
    const highlightedDataId = row.table.options.meta!.highlightedDataId;
    const isHighlighted =
        highlightedDataId !== null &&
        uuidToString(highlightedDataId) === uuidToString(data.Id);
    return (
        <tr
            id={`data-${data.Id}`}
            data-id={data.Id}
            className={classNames(
                "group transition-colors duration-300",
                className,
                {
                    "bg-primary-200 dark:bg-primary-700 outline outline-primary-600 dark:outline-primary-300":
                        isHighlighted,
                    "hover:bg-primary-800": !isHighlighted,
                },
            )}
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
                <DataPreviewExternal data={data_id} sources={preview.Preview} />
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

interface DataPreviewExternalProps {
    data: UUIDTypes;
    sources: DataSource[];
}
function DataPreviewExternal({ data, sources }: DataPreviewExternalProps) {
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
