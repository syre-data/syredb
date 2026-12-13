import Icon from "@/icon";
import {
    DbPermissionDataCreate,
    DbPermissionDataOriginCreate,
    DbPermissionDataOriginModify,
    DbPermissionDataReadAll,
    DbPermissionDataSchemaCreate,
    DbPermissionDataSchemaModify,
    DbPermissionDataTypeCreate,
    DbPermissionDataTypeModify,
    DbPermissionDataTypeTransformCreate,
    DbPermissionDataTypeTransformModify,
    DbPermissionOwner,
    DbPermissionProjectCreate,
    DbPermissionUserCreate,
    DbPermissionUserModify,
    type DbPermission,
    type DbPermissionRx,
} from "@/types";
import type { FieldWithValue } from "@tanstack/react-form";
import type { ComponentProps } from "react";

interface DbPermissionsProps extends ComponentProps<"fieldset"> {
    field: FieldWithValue<DbPermission[]>;
    dbPermissions: DbPermissionRx[];
    canAssignDbOwner: boolean;
}
export default function ({
    field,
    dbPermissions,
    canAssignDbOwner,
    className,
    ...props
}: DbPermissionsProps) {
    function dbPermissionDescription(permission: DbPermission) {
        const perm = dbPermissions.find((rx) => rx.Id === permission);
        if (perm === undefined) {
            throw new Error(`invalid database permission ${permission}`);
        }

        return perm.Description;
    }

    function togglePermission(
        prev: DbPermission[],
        permission: DbPermission,
        on: boolean,
    ): DbPermission[] {
        return on
            ? [...prev, permission]
            : prev.filter((p) => p !== permission);
    }

    return (
        <fieldset
            className={`grid grid-cols-[max-content_auto] gap-2 ${className ?? ""}`}
            {...props}
        >
            <legend className="text-lg font-semibold contents">
                <h2 className="px-4 py-2">Database permissions</h2>
            </legend>
            {canAssignDbOwner && (
                <section className="grid col-span-full grid-cols-subgrid border-b border-gray-400 dark:border-gray-700 pb-2">
                    <h3 className="col-1 px-4 font-semibold">Owner</h3>
                    <label
                        className="col-2"
                        title={dbPermissionDescription(DbPermissionOwner)}
                    >
                        <input
                            type="checkbox"
                            value={DbPermissionOwner}
                            className="input-basic"
                            checked={field.value.includes(DbPermissionOwner)}
                            onChange={(e) => {
                                const checked = e.target.checked;

                                field.handleChange((prev) =>
                                    togglePermission(
                                        prev,
                                        DbPermissionOwner,
                                        checked,
                                    ),
                                );
                            }}
                        />
                        <span className="sr-only">Owner</span>
                    </label>
                </section>
            )}
            <section className="grid col-span-full grid-cols-subgrid gap-y-2 border-b border-gray-400 dark:border-gray-700 pb-2">
                <h3 className="col-span-full px-4">Workspace</h3>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.Folder />
                        Projects
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionProjectCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionProjectCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionProjectCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionProjectCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                    </div>
                </div>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.Data />
                        Data
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataReadAll,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataReadAll}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataReadAll,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataReadAll,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Read all</span>
                        </label>
                    </div>
                </div>
            </section>
            <section className="grid col-span-full grid-cols-subgrid gap-y-2 border-b border-gray-400 dark:border-gray-700 pb-2">
                <h3 className="col-span-full px-4">Admin</h3>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.User />
                        Users
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionUserCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionUserCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionUserCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionUserCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                        <label
                            title={dbPermissionDescription(
                                DbPermissionUserModify,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionUserModify}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionUserModify,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionUserModify,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Modify</span>
                        </label>
                    </div>
                </div>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.Columns />
                        Data schemas
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataSchemaCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataSchemaCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataSchemaCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataSchemaCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataSchemaModify,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataSchemaModify}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataSchemaModify,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataSchemaModify,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Modify</span>
                        </label>
                    </div>
                </div>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.DataType />
                        Data types
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataTypeCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataTypeCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataTypeCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataTypeCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataTypeModify,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataTypeModify}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataTypeModify,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataTypeModify,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Modify</span>
                        </label>
                    </div>
                </div>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.Function />
                        Data type transforms
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataTypeTransformCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataTypeTransformCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataTypeTransformCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataTypeTransformCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataTypeTransformModify,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataTypeTransformModify}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataTypeTransformModify,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataTypeTransformModify,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Modify</span>
                        </label>
                    </div>
                </div>
                <div className="grid col-span-full grid-cols-subgrid">
                    <span className="col-1 px-4 font-semibold flex gap-2 items-center">
                        <Icon.LocationPin />
                        Data origins
                    </span>
                    <div className="col-2 flex gap-4">
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataOriginCreate,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataOriginCreate}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataOriginCreate,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataOriginCreate,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Create</span>
                        </label>
                        <label
                            title={dbPermissionDescription(
                                DbPermissionDataOriginModify,
                            )}
                        >
                            <input
                                type="checkbox"
                                value={DbPermissionDataOriginModify}
                                className="input-basic"
                                checked={field.value.includes(
                                    DbPermissionDataOriginModify,
                                )}
                                onChange={(e) => {
                                    const checked = e.target.checked;

                                    field.handleChange((prev) =>
                                        togglePermission(
                                            prev,
                                            DbPermissionDataOriginModify,
                                            checked,
                                        ),
                                    );
                                }}
                                disabled={field.value.includes(
                                    DbPermissionOwner,
                                )}
                            />
                            <span className="pl-2">Modify</span>
                        </label>
                    </div>
                </div>
            </section>
        </fieldset>
    );
}
