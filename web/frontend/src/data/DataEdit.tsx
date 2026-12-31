import {
    hasDataPermission,
    MouseButton,
    QUERY_KEY_DATA,
    QUERY_KEY_USER_PROJECTS,
    timestampToString,
    uuidToString,
} from "@/common";
import {
    InputPropertyValue,
    Loading,
    SelectPropertyType,
    StandardError,
} from "@/components";
import {
    stringToPropertyValue,
    typeStringToVariant,
    valueIsCompatibleWithType,
    valueToString,
} from "@/components/Property";
import { VisibilityFormToggle, VisibilityBadge } from "@/components/Visibility";
import type { AppError } from "@/errors";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import projectService from "@/service/project.service";
import {
    PropertyTypeString,
    VisibilityPrivate,
    type PropertyValueUpdate,
    type DataNoteCreate,
    type DataProjectResources,
    type DataRx,
    type DataType,
    type Property,
    type PropertyType,
    type User,
    PropertyTypeQuantity,
    PropertyTypeBool,
    type DataResourcesPatch,
    type DataCreator,
    DataCreatorTypeUser,
    DataCreatorTypeTransform,
    type DataCreatorType,
    type DataCreatorUserInfo,
    type DataCreatorTransformInfo,
    type ProjectWithUserPermission,
    ProjectPermissionOwner,
    ProjectPermissionDataCreate,
    DataPermissionModify,
    type DataPermission,
    DataPermissionPropertiesModify,
    DataPermissionNoteCreate,
} from "@/types";
import { useForm, useSelector } from "@tanstack/react-form";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { StatusCodes } from "http-status-codes";
import {
    Suspense,
    useState,
    type ComponentProps,
    type MouseEvent,
    type SubmitEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link, useNavigate, useParams } from "react-router";
import { Navigate } from "react-router";
import { toast } from "sonner";
import type { UUIDTypes } from "uuid";

export default function () {
    const { data_id } = useParams();
    if (!data_id) {
        return <Navigate to="/" replace />;
    }

    return (
        <ErrorBoundary FallbackComponent={LoadError}>
            <Suspense fallback={<Loading />}>
                <DataEdit data_id={data_id} />
            </Suspense>
        </ErrorBoundary>
    );
}

function LoadError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data"}
        />
    );
}

interface PropertiesUpdate {
    properties: Property[];
    removed: Array<Property>;
    created: Array<PropertyCreate>;
}

function prepareProperties(value: PropertiesUpdate, defaults: Property[]) {
    const removed = value.removed.map((property) => property.Key);
    const created = value.created.map((property) => {
        let value;
        if (property.type === PropertyTypeQuantity) {
            value = {
                Magnitude: property.value.magnitude,
                Unit: property.value.unit,
            };
        } else {
            try {
                value = stringToPropertyValue(property.value, property.type);
            } catch (err) {
                throw new Error(
                    `could not convert value '${property.value}' (type ${typeof property.value}) to type ${property.type}`,
                );
            }
        }
        return {
            Key: property.key,
            Type: property.type,
            Value: value,
        } as Property;
    });
    const updated = value.properties
        .map((property) => {
            let value = property.Value;
            if (typeof value === "string") {
                value = stringToPropertyValue(property.Value, property.Type);
            }

            if (!valueIsCompatibleWithType(value, property.Type)) {
                throw new Error(
                    `property value '${property.Value}' incompatible with type ${property.Type}`,
                );
            }

            return {
                Key: property.Key,
                Value: value,
            } as PropertyValueUpdate;
        })
        .filter((property) => {
            const initial = defaults.find((def) => def.Key === property.Key);
            if (initial === undefined) {
                throw new Error(`invalid property ${property.Key}`);
            }

            return initial.Value !== property.Value;
        });

    if (
        value.removed.length === 0 &&
        created.length === 0 &&
        updated.length === 0
    ) {
        console.info("no changes to properties");
        return;
    }

    return {
        Remove: removed,
        Create: created,
        ValuesUpdate: updated,
    };
}

function formDefaults(data: DataRx, properties: Property[]) {
    return {
        visibility: data.Visibility,
        properties: {
            properties: properties.toSorted((a, b) =>
                a.Key.localeCompare(b.Key),
            ),
            removed: new Array<Property>(),
            created: new Array<PropertyCreate>(),
        } satisfies PropertiesUpdate,
        notes: new Array<DataNoteCreate>(),
        projects: new Array<{
            Project: string;
            Label?: string;
            IncludeChildren: boolean;
        }>(),
    };
}

function useFormData(data: DataRx, properties: Property[]) {
    const queryClient = useQueryClient();

    return useForm({
        defaultValues: formDefaults(data, properties),
        validators: [
            {
                triggers: ["change"],
                run: ({ value, createErrorMap }) => {
                    const errors = createErrorMap({});
                    for (const [
                        idx,
                        property,
                    ] of value.properties.created.entries()) {
                        if (property.key === "") {
                            continue;
                        }

                        const duplicateCreated = value.properties.created.some(
                            (other, otherIdx) =>
                                otherIdx !== idx && other.key === property.key,
                        );
                        const duplicateExisting =
                            value.properties.properties.some(
                                (other) => other.Key === property.key,
                            );
                        if (duplicateCreated || duplicateExisting) {
                            errors.addFieldError(
                                `properties.created[${idx}].key`,
                                "Key must be unique",
                            );
                        }
                    }

                    return errors;
                },
            },
        ],
        onSubmit: async ({ value, formApi }) => {
            const properties = prepareProperties(
                value.properties,
                formApi.defaultValues.properties.properties,
            );
            const update = {
                Id: uuidToString(data.Id),
                Visibility: value.visibility,
                Properties: properties,
                Notes: value.notes,
                ProjectMemberships: value.projects,
            } as DataResourcesPatch;

            await dataService
                .dataResourcesPatch(update)
                .then((_) => {
                    queryClient.invalidateQueries({
                        queryKey: [QUERY_KEY_DATA, uuidToString(data.Id)],
                    });

                    let updatedProperties = structuredClone(
                        value.properties.properties,
                    );
                    if (update.Properties) {
                        updatedProperties = updatedProperties.filter((prop) =>
                            update.Properties?.Remove.includes(prop.Key),
                        );
                        updatedProperties = updatedProperties.concat(
                            update.Properties.Create,
                        );
                        for (const val of update.Properties.ValuesUpdate) {
                            const prop = updatedProperties.find(
                                (prop) => prop.Key === val.Key,
                            );
                            if (!prop) {
                                continue;
                            }

                            prop.Value = val.Value;
                        }
                        updatedProperties = updatedProperties.toSorted((a, b) =>
                            a.Key.localeCompare(b.Key),
                        );
                    }

                    const newDefaults = {
                        visibility: update.Visibility,
                        properties: {
                            properties: updatedProperties,
                            created: [],
                            removed: [],
                        },
                        notes: update.Notes,
                        projects: [],
                    };
                    formApi.reset(newDefaults);

                    toast.success("Data updated");
                })
                .catch(async (err: AppError) => {
                    if (err.status === StatusCodes.FORBIDDEN) {
                        toast.warning(
                            "You do not have permission to update this data",
                        );
                    }
                    if (err.status === StatusCodes.SERVICE_UNAVAILABLE) {
                        try {
                            const resources = await queryClient.query({
                                queryKey: [
                                    QUERY_KEY_DATA,
                                    uuidToString(data.Id),
                                ],
                                queryFn: () => dataService.dataGet(data.Id),
                                staleTime: 0,
                            });
                            formApi.reset(
                                formDefaults(
                                    resources.Data as DataRx,
                                    resources.Properties as Property[],
                                ),
                            );
                            toast.info(
                                "Somebody else updated this data. The form now shows the latest data. Review it and try again.",
                            );
                        } catch (refreshError) {
                            console.error(
                                "Could not refresh data after a concurrent update",
                                refreshError,
                            );
                            toast.error(
                                "Could not refresh data after a concurrent update. Reload the page before trying again.",
                            );
                        }
                    }
                });
        },
    });
}
type DataFormApi = ReturnType<typeof useFormData>;

interface DataEditProps {
    data_id: UUIDTypes;
}
function DataEdit({ data_id }: DataEditProps) {
    const navigate = useNavigate();
    const { data: resources } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA, uuidToString(data_id)],
        queryFn: async () => await dataService.dataGet(data_id),
    });
    const { data: projects } = useSuspenseQuery({
        queryKey: [QUERY_KEY_USER_PROJECTS],
        queryFn: projectService.userProjects,
    });

    const data = resources.Data as DataRx;
    const dataType = resources.DataType as DataType;
    const creator = resources.Creator as DataCreator;
    const properties = resources.Properties as Property[];
    const notes = resources.Notes as Note[];
    const dataProjects = resources.ProjectResources as DataProjectResources[];
    const users = resources.Users as User[];
    const permissions = resources.Permissions as DataPermission[];
    const form = useFormData(data, properties);

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    function update(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        form.handleSubmit();
    }

    const canModifyData = hasDataPermission(DataPermissionModify, permissions);
    const canModifyProperties = hasDataPermission(
        DataPermissionPropertiesModify,
        permissions,
    );
    const canCreateNotes = hasDataPermission(
        DataPermissionNoteCreate,
        permissions,
    );
    return (
        <div className="pb-4">
            <Header
                dataType={dataType}
                timestamp={data.Timestamp}
                creatorType={data.CreatorType}
                creator={creator}
            />
            <form className=" pt-2 flex flex-col gap-2" onSubmit={update}>
                <DataEditVisibility form={form} disabled={!canModifyData} />
                <div className="pt-2 flex flex-col gap-4 divide-y divide-gray-500">
                    <DataProperties
                        form={form}
                        disabled={!canModifyProperties}
                        className="pb-4"
                    />
                    <DataNotes
                        form={form}
                        notes={notes}
                        users={users}
                        disabled={!canCreateNotes}
                        className="pb-4"
                    />
                    {projects.length === 0 ? (
                        <UserProjectsEmpty />
                    ) : (
                        <DataProjects
                            form={form}
                            dataProjects={dataProjects}
                            userProjects={projects}
                            users={users}
                        />
                    )}
                </div>
                <form.Subscribe
                    selector={(state) => [state.canSubmit, state.isSubmitting]}
                >
                    {([canSubmit, isSubmitting]) => (
                        <div className="px-4 pt-2 flex gap-2 justify-between">
                            <div>
                                <button
                                    type="submit"
                                    className="btn-submit"
                                    disabled={!canSubmit}
                                >
                                    {isSubmitting ? "Saving" : "Save"}
                                </button>
                            </div>
                            <div className="flex gap-2">
                                <button
                                    type="reset"
                                    className="btn-cancel"
                                    disabled={!canSubmit}
                                    onClick={(_) => form.reset()}
                                >
                                    Reset
                                </button>
                                <button
                                    type="reset"
                                    className="btn-cancel"
                                    disabled={!canSubmit}
                                    onClick={cancel}
                                >
                                    Cancel
                                </button>
                            </div>
                        </div>
                    )}
                </form.Subscribe>
            </form>
        </div>
    );
}

interface HeaderProps extends ComponentProps<"div"> {
    dataType: DataType;
    timestamp: Date;
    creatorType: DataCreatorType;
    creator: DataCreator;
}
function Header({
    dataType,
    timestamp,
    creatorType,
    creator,
    ...props
}: HeaderProps) {
    return (
        <div {...props}>
            <div className="px-4 pt-2 flex justify-between">
                <div className="group flex gap-2">
                    <h1 className="title flex gap-2 items-center">
                        <Icon.Data />
                        Data
                    </h1>
                </div>
            </div>
            <div className="pt-2 px-4 flex gap-2">
                <div className="card">
                    <div className="px-4 pt-2">Data type</div>
                    <div className="flex gap-2 items-center justify-end text-right px-4 pb-2 font-semibold">
                        <Icon.DataType />
                        <Link
                            to={`/data-type/${dataType.Id}`}
                            className="hover:underline"
                            title={dataType.Description}
                        >
                            {dataType.Label}
                        </Link>
                    </div>
                </div>
                <div className="card">
                    <div className="px-4 pt-2">Created at</div>
                    <div className="flex gap-2 items-center justify-end text-right px-4 pb-2 font-semibold">
                        <Icon.Calendar />
                        <span className="select-all">
                            {timestampToString(timestamp)}
                        </span>
                    </div>
                </div>
                <HeaderCardCreator
                    creatorType={creatorType}
                    creator={creator}
                />
            </div>
        </div>
    );
}

interface HeaderCardCreatorProps extends ComponentProps<"div"> {
    creatorType: DataCreatorType;
    creator: DataCreator;
}
function HeaderCardCreator({
    creatorType,
    creator,
    className,
    ...props
}: HeaderCardCreatorProps) {
    switch (creatorType) {
        case DataCreatorTypeUser:
            const uCreator = creator as DataCreatorUserInfo;
            return (
                <div className="contents">
                    <div className={`card ${className ?? ""}`} {...props}>
                        <div className="px-4 pt-2">Created by</div>
                        <div className="flex gap-2 items-center justify-end text-right px-4 pb-2 font-semibold">
                            <Icon.User />
                            <Link
                                to={`/user/${uCreator.User.Id}`}
                                className="hover:underline"
                            >
                                {uCreator.User.Name && uCreator.User.Email}
                            </Link>
                        </div>
                    </div>
                    <div className={`card ${className ?? ""}`} {...props}>
                        <div className="px-4 pt-2">Origin</div>
                        <div className="flex gap-2 items-center justify-end text-right px-4 pb-2 font-semibold">
                            <Icon.LocationPin />
                            <Link
                                to={`/data-origin/${uCreator.Origin.Id}`}
                                className="hover:underline"
                                title={uCreator.Origin.Description}
                            >
                                {uCreator.Origin.Label}
                            </Link>
                        </div>
                    </div>
                </div>
            );
        case DataCreatorTypeTransform:
            const tCreator = creator as DataCreatorTransformInfo;
            return (
                <div className={`card ${className ?? ""}`} {...props}>
                    <div className="px-4 pt-2">Created by</div>
                    <div className="flex gap-2 items-center justify-end text-right px-4 pb-2 font-semibold">
                        <Icon.Function />
                        <Link
                            to={`/data-type-transform/${tCreator.Id}`}
                            className="hover:underline"
                            title={tCreator.Description}
                        >
                            {tCreator.Label}
                        </Link>
                    </div>
                </div>
            );
        default:
            throw new Error(`invalid data creator type ${creatorType}`);
    }
}

interface DataEditFormProps {
    form: DataFormApi;
    disabled: boolean;
}
function DataEditVisibility({ form, disabled }: DataEditFormProps) {
    if (disabled) {
        <div>
            return <VisibilityBadge visibility={form.state.values.visibility} />
        </div>;
    } else {
        return (
            <div className="px-4">
                <form.Field name="visibility">
                    {(field) => {
                        return (
                            <VisibilityFormToggle
                                value={form.state.values.visibility}
                                className="text-sm"
                                onChange={(visibility) =>
                                    field.handleChange(visibility)
                                }
                            />
                        );
                    }}
                </form.Field>
            </div>
        );
    }
}

interface DataPropertiesProps extends ComponentProps<"div"> {
    form: DataFormApi;
    disabled: boolean;
}

function DataProperties({
    form,
    disabled,
    className,
    ...props
}: DataPropertiesProps) {
    function create_property(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        form.pushFieldValue("properties.created", {
            key: "",
            type: PropertyTypeString,
            value: "",
        });
    }

    return (
        <div className={`group ${className}`} {...props}>
            <div>
                <div className="px-4 flex gap-2 items-baseline">
                    <Icon.Tag />
                    <h2 className="text-xl font-bold">Properties</h2>
                    {disabled || (
                        <div>
                            <button
                                type="button"
                                className="btn-cmd"
                                onMouseDown={create_property}
                                title="Add a new property"
                            >
                                <Icon.Plus />
                            </button>
                        </div>
                    )}
                </div>
                {disabled && (
                    <div className="px-4 text-secondary text-sm">
                        You do not have permission to modify properties
                    </div>
                )}
            </div>
            <form.Subscribe
                selector={(state) =>
                    state.values.properties.properties.length +
                    state.values.properties.created.length +
                    state.values.properties.removed.length
                }
            >
                {(count) =>
                    count === 0 ? (
                        <DataPropertiesEmpty />
                    ) : (
                        <DataPropertiesContent
                            form={form}
                            disabled={disabled}
                        />
                    )
                }
            </form.Subscribe>
        </div>
    );
}

interface DataPropertiesEmptyProps {}
function DataPropertiesEmpty({}: DataPropertiesEmptyProps) {
    return <div className="px-4 pt-2 text-secondary">(no properties)</div>;
}

interface DataPropertiesContentProps {
    form: DataFormApi;
    disabled: boolean;
}
function DataPropertiesContent({ form, disabled }: DataPropertiesContentProps) {
    if (disabled) {
        return (
            <table>
                <tbody>
                    {form
                        .getFieldValue("properties.properties")
                        .map((property) => (
                            <tr key={property.Key}>
                                <th className="pr-2 py-1 text-left">
                                    {property.Key}
                                </th>
                                <td className="px-2 py-1">{property.Type}</td>
                                <td className="px-2 py-1">
                                    {valueToString(property)}
                                </td>
                            </tr>
                        ))}
                </tbody>
            </table>
        );
    }

    return (
        <div className="px-4 pt-2 flex flex-col gap-2">
            <div>
                <table>
                    <tbody>
                        <form.ArrayField name="properties.properties">
                            {(properties) => {
                                return (
                                    <>
                                        {properties.value.map(
                                            (property, idx) => (
                                                <DataPropertyItem
                                                    key={property.Key}
                                                    form={form}
                                                    idx={idx}
                                                    property={property}
                                                />
                                            ),
                                        )}
                                    </>
                                );
                            }}
                        </form.ArrayField>
                    </tbody>
                </table>
                <table>
                    <tbody>
                        <form.ArrayField name="properties.created">
                            {(properties) => (
                                <>
                                    {properties.value.map((property, idx) => (
                                        <DataPropertyCreateItem
                                            key={idx}
                                            form={form}
                                            idx={idx}
                                            property={property}
                                        />
                                    ))}
                                </>
                            )}
                        </form.ArrayField>
                    </tbody>
                </table>
                <table>
                    <tbody>
                        <form.ArrayField name="properties.removed">
                            {(properties) => (
                                <>
                                    {properties.value.map((property, idx) => (
                                        <DataPropertyRemovedItem
                                            key={property.Key}
                                            form={form}
                                            idx={idx}
                                            property={property}
                                        />
                                    ))}
                                </>
                            )}
                        </form.ArrayField>
                    </tbody>
                </table>
            </div>
        </div>
    );
}

interface DataPropertyItemProps {
    form: DataFormApi;
    idx: number;
    property: Property;
}
function DataPropertyItem({ form, idx, property }: DataPropertyItemProps) {
    function remove(e: MouseEvent<HTMLButtonElement>, idx: number) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        const removing = form.state.values.properties.properties[idx]!;
        const idx_insert = form.state.values.properties.removed.findIndex(
            (property) => property.Key.localeCompare(removing.Key) > 0,
        );
        if (idx_insert === -1) {
            form.pushFieldValue("properties.removed", removing);
        } else {
            form.insertFieldValue("properties.removed", idx_insert, removing);
        }

        form.removeFieldValue("properties.properties", idx);
    }

    return (
        <tr className="group/row">
            <th className="pr-2 py-1 text-left">{property.Key}</th>
            <td className="px-2 py-1">{property.Type}</td>
            <td className="px-2 py-1">
                <form.Field name={`properties.properties[${idx}].Value`}>
                    {(pvalue) => {
                        let value = pvalue.value;
                        if (typeof value === "string") {
                            value = stringToPropertyValue(value, property.Type);
                        }
                        if (property.Type === PropertyTypeQuantity) {
                            value = {
                                magnitude: value.Magnitude,
                                unit: value.Unit,
                            };
                        }

                        return (
                            <div className="flex gap-2">
                                <InputPropertyValue
                                    name={pvalue.name}
                                    type={property.Type}
                                    className="input-basic"
                                    value={value}
                                    onChange={(e) => {
                                        let update;
                                        if (
                                            property.Type === PropertyTypeBool
                                        ) {
                                            update = e.target.checked;
                                        } else if (
                                            property.Type ===
                                            PropertyTypeQuantity
                                        ) {
                                            if (
                                                e.target.name ===
                                                `properties[${idx}].Value.magnitude`
                                            ) {
                                                update = {
                                                    magnitude: parseFloat(
                                                        e.target.value,
                                                    ),
                                                    unit: value.unit,
                                                };
                                            } else if (
                                                e.target.name ===
                                                `properties[${idx}].Value.unit`
                                            ) {
                                                update = {
                                                    magnitude: value.magnitude,
                                                    unit: e.target.value.trim(),
                                                };
                                            } else {
                                                throw new Error(
                                                    `unknown field '${e.target.name}'`,
                                                );
                                            }
                                        } else {
                                            update = stringToPropertyValue(
                                                e.target.value,
                                                property.Type,
                                            );
                                        }

                                        pvalue.handleChange(update);
                                    }}
                                    placeholder="Value"
                                />
                            </div>
                        );
                    }}
                </form.Field>
            </td>
            <td className="pl-2 py-1">
                <div className=" invisible group-hover/row:visible">
                    <button
                        type="button"
                        className="btn-cmd"
                        onMouseDown={(e) => remove(e, idx)}
                        title={`Remove property ${property.Key}`}
                    >
                        <Icon.Minus />
                    </button>
                </div>
            </td>
        </tr>
    );
}

interface PropertyCreate {
    key?: string;
    type: PropertyType;
    value: any;
}

interface DataPropertyCreatedItemProps {
    form: DataFormApi;
    idx: number;
    property: PropertyCreate;
}
function DataPropertyCreateItem({
    form,
    idx,
    property,
}: DataPropertyCreatedItemProps) {
    function remove(e: MouseEvent<HTMLButtonElement>, idx: number) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        form.removeFieldValue("properties.created", idx);
    }

    return (
        <tr>
            <td className="pr-2 py-1">
                <form.Field name={`properties.created[${idx}].key`}>
                    {(key) => (
                        <input
                            name={key.name}
                            type="text"
                            min="1"
                            className="input-basic invalid:border-syre-red-600 dark:invalid:border-syre-red-500"
                            placeholder="Key"
                            value={key.value}
                            onChange={(e) =>
                                key.handleChange(e.target.value.trim())
                            }
                            required
                        />
                    )}
                </form.Field>
            </td>
            <td className="px-2 py-1">
                <form.Field name={`properties.created[${idx}].type`}>
                    {(ptype) => (
                        <SelectPropertyType
                            name={ptype.name}
                            className="input-basic"
                            value={ptype.value}
                            onChange={(e) =>
                                ptype.handleChange(
                                    typeStringToVariant(e.target.value)!,
                                )
                            }
                        />
                    )}
                </form.Field>
            </td>
            <td className="px-2 py-1">
                <div className="flex gap-2">
                    <form.Subscribe
                        selector={(state) =>
                            state.values.properties.created[idx]?.type!
                        }
                    >
                        {(property_type) => (
                            <form.Field
                                name={`properties.created[${idx}].value`}
                            >
                                {(pvalue) => {
                                    let value = pvalue.value;
                                    if (typeof value === "string") {
                                        value = stringToPropertyValue(
                                            value,
                                            property.type,
                                        );
                                    }
                                    if (
                                        property.type === PropertyTypeQuantity
                                    ) {
                                        value = {
                                            magnitude: value.Magnitude,
                                            unit: value.Unit,
                                        };
                                    }

                                    return (
                                        <InputPropertyValue
                                            name={pvalue.name}
                                            type={property_type}
                                            className="input-basic"
                                            placeholder="Value"
                                            onChange={(e) => {
                                                let update;
                                                if (
                                                    property.type ===
                                                    PropertyTypeBool
                                                ) {
                                                    update = e.target.checked;
                                                } else if (
                                                    property_type ===
                                                    PropertyTypeQuantity
                                                ) {
                                                    if (
                                                        e.target.name ===
                                                        `created[${idx}].value.magnitude`
                                                    ) {
                                                        update = {
                                                            magnitude:
                                                                parseFloat(
                                                                    e.target
                                                                        .value,
                                                                ),
                                                            unit: pvalue.value
                                                                .unit,
                                                        };
                                                    } else if (
                                                        e.target.name ===
                                                        `created[${idx}].value.unit`
                                                    ) {
                                                        update = {
                                                            magnitude:
                                                                pvalue.value
                                                                    .magnitude,
                                                            unit: e.target.value.trim(),
                                                        };
                                                    } else {
                                                        throw new Error(
                                                            `unknown field '${e.target.name}'`,
                                                        );
                                                    }
                                                } else {
                                                    update =
                                                        stringToPropertyValue(
                                                            e.target.value,
                                                            property.type,
                                                        );
                                                }

                                                pvalue.handleChange(update);
                                            }}
                                        />
                                    );
                                }}
                            </form.Field>
                        )}
                    </form.Subscribe>
                </div>
            </td>
            <td className="pl-2 py-1">
                <button
                    type="button"
                    className="btn-cmd"
                    onMouseDown={(e) => remove(e, idx)}
                    title="Remove new property"
                >
                    <Icon.Minus />
                </button>
            </td>
        </tr>
    );
}

interface DataPropertyRemovedItemProps {
    // form: PropertiesFormApi;
    form: DataFormApi;
    idx: number;
    property: Property;
}
function DataPropertyRemovedItem({
    form,
    idx,
    property,
}: DataPropertyRemovedItemProps) {
    function keep(e: MouseEvent<HTMLButtonElement>, idx: number) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        const restoring = form.state.values.properties.removed[idx]!;
        const idx_insert = form.state.values.properties.properties.findIndex(
            (property) => property.Key.localeCompare(restoring.Key) > 0,
        );
        if (idx_insert === -1) {
            form.pushFieldValue("properties.properties", restoring);
        } else {
            form.insertFieldValue(
                "properties.properties",
                idx_insert,
                restoring,
            );
        }

        form.removeFieldValue("properties.removed", idx);
    }

    return (
        <tr className="group/row">
            <th className="pr-2 py-1 text-left text-secondary">
                {property.Key}
            </th>
            <td className="px-2 py-1 text-secondary">{property.Type}</td>
            <td className="px-2 py-1 text-secondary">
                {valueToString(property)}
            </td>
            <td className="pl-2 py-1">
                <div className=" invisible group-hover/row:visible">
                    <button
                        type="button"
                        className="btn-cmd"
                        onMouseDown={(e) => keep(e, idx)}
                        title={`Keep property ${property.Key}`}
                    >
                        <Icon.Plus />
                    </button>
                </div>
            </td>
        </tr>
    );
}

interface DataNotesProps extends ComponentProps<"div"> {
    form: DataFormApi;
    notes: Note[];
    users: User[];
    disabled: boolean;
}
function DataNotes({
    form,
    notes,
    users,
    disabled,
    className,
    ...props
}: DataNotesProps) {
    function create_note(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        form.pushFieldValue("notes", {
            Timestamp: new Date(),
            Visibility: VisibilityPrivate,
            Content: "",
        });
    }

    return (
        <div className={`group ${className}`} {...props}>
            <div>
                <div className="px-4 flex gap-2 items-baseline">
                    <Icon.Notebook />
                    <h2 className="text-xl font-bold">Notes</h2>
                    {disabled || (
                        <div>
                            <button
                                type="button"
                                className="btn-cmd"
                                onMouseDown={create_note}
                                title="Create a new note"
                            >
                                <Icon.Plus />
                            </button>
                        </div>
                    )}
                </div>
                {disabled && (
                    <div className="px-4 text-secondary text-sm">
                        You do not have permission to create notes.
                    </div>
                )}
            </div>
            <form.Subscribe selector={(state) => state.values.notes.length}>
                {(count) =>
                    notes.length + count === 0 ? (
                        <DataNotesEmpty />
                    ) : (
                        <DataNotesContent
                            form={form}
                            notes={notes}
                            users={users}
                        />
                    )
                }
            </form.Subscribe>
        </div>
    );
}

function DataNotesEmpty() {
    return <div className="px-4 pt-2 text-secondary">(no notes)</div>;
}

interface DataNotesContentProps {
    form: DataFormApi;
    notes: Note[];
    users: User[];
}
function DataNotesContent({ form, notes, users }: DataNotesContentProps) {
    notes.sort((a, b) => b.Timestamp.valueOf() - a.Timestamp.valueOf());
    return (
        <div className="px-4 flex flex-col gap-4">
            <div>
                <form.ArrayField name="notes">
                    {(notes) => {
                        return (
                            <div className="flex flex-col gap-4 divide-y divide-gray-400 dark:divide-gray-600">
                                {notes.value.map((_, idx) => (
                                    <DataNoteCreate
                                        key={idx}
                                        form={form}
                                        idx={idx}
                                        className="pb-4"
                                    />
                                ))}
                            </div>
                        );
                    }}
                </form.ArrayField>
            </div>
            <ol>
                {notes.map((note, idx) => {
                    const creator = users.find(
                        (user) => user.Id === note.Creator,
                    );
                    return <DataNote key={idx} note={note} creator={creator} />;
                })}
            </ol>
        </div>
    );
}

interface DataNoteCreateProps extends ComponentProps<"div"> {
    form: DataFormApi;
    idx: number;
}
function DataNoteCreate({
    form,
    idx,
    className,
    ...props
}: DataNoteCreateProps) {
    function remove(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        form.removeFieldValue("notes", idx);
    }

    return (
        <div className={`flex gap-2 group ${className}`} {...props}>
            <div>
                <div className="flex gap-2 items-baseline">
                    <form.Field name={`notes[${idx}].Timestamp`}>
                        {(timestamp) => (
                            <label>
                                <span className="sr-only">Created</span>
                                <input
                                    type="datetime-local"
                                    name={timestamp.name}
                                    value={timestampToString(timestamp.value)}
                                    onChange={(e) =>
                                        timestamp.handleChange(
                                            new Date(e.target.value),
                                        )
                                    }
                                    max={timestampToString(new Date())}
                                />
                            </label>
                        )}
                    </form.Field>
                    <form.Field name={`notes[${idx}].Visibility`}>
                        {(field) => (
                            <VisibilityFormToggle
                                className="text-sm"
                                value={field.value}
                                onChange={field.handleChange}
                            />
                        )}
                    </form.Field>
                </div>
                <div className="pt-2">
                    <form.Field name={`notes[${idx}].Content`}>
                        {(content) => (
                            <textarea
                                placeholder="Content..."
                                className="input-basic w-full h-28"
                                minLength={1}
                                onChange={(e) =>
                                    content.handleChange(e.target.value)
                                }
                            />
                        )}
                    </form.Field>
                </div>
            </div>
            <div className="invisible group-hover:visible">
                <button
                    type="button"
                    className="btn-cmd"
                    onMouseDown={remove}
                    title="Remove new note"
                >
                    <Icon.Minus />
                </button>
            </div>
        </div>
    );
}

interface DataNoteProps {
    note: Note;
    creator?: User;
}
function DataNote({ note, creator }: DataNoteProps) {
    let creatorName = "(unknown)";
    if (creator) {
        if (creator.Name) {
            creatorName = creator.Name;
        } else if (creator.Email) {
            creatorName = creator.Email;
        } else {
            creatorName = uuidToString(creator.Id);
        }
    }

    return (
        <li className="border rounded overflow-hidden">
            <div className="flex gap-2 items-center px-4 py-2 bg-gray-200 dark:bg-gray-700">
                <div>{timestampToString(note.Timestamp)}</div>
                <div className="flex gap-2 items-baseline">
                    <Icon.User />
                    {creatorName}
                </div>
                <div>
                    <VisibilityBadge
                        className="text-sm"
                        visibility={note.Visibility}
                    />
                </div>
            </div>
            <div className="px-4 py-2">{note.Content}</div>
        </li>
    );
}

function UserProjectsEmpty() {
    return (
        <div>
            <div className="px-4 flex gap-2 items-center">
                <Icon.Folder />
                <h2 className="text-xl font-bold">Projects</h2>
            </div>
            <div className="pt-2 px-4">
                <p>You do not have permission to add data to any projects.</p>
                <p>
                    Either ask a project owner to give you data ceation
                    permissions or create your own project from your dashboard.
                </p>
            </div>
        </div>
    );
}

interface DataProjectsProps {
    form: DataFormApi;
    dataProjects: DataProjectResources[];
    userProjects: ProjectWithUserPermission[];
    users: User[];
}
function DataProjects({
    form,
    dataProjects,
    userProjects,
    users,
}: DataProjectsProps) {
    const projectIds = useSelector(form.atom, (state) =>
        state.values.projects.map((project) => project.Project),
    );
    const memberIds = [
        ...projectIds,
        ...dataProjects.map((project) => uuidToString(project.Project.Id)),
    ];
    const [addToProjectVisible, setAddProjectVisible] = useState(false);
    const [selectedProjectId, setSelectedProjectId] = useState("");
    const availableProjects = userProjects.filter((project) => {
        const pid = uuidToString(project.Project.Id);
        return (
            (project.Permissions.includes(ProjectPermissionOwner) ||
                project.Permissions.includes(ProjectPermissionDataCreate)) &&
            !memberIds.includes(pid)
        );
    });

    return (
        <div>
            <div className="pb-2">
                <div className="px-4 flex gap-2 items-center">
                    <Icon.Folder />
                    <h2 className="text-xl font-bold">Projects</h2>
                    <button
                        type="button"
                        className="btn-cmd"
                        onMouseDown={(e) => {
                            if (e.button !== MouseButton.Primary) {
                                return;
                            }

                            setAddProjectVisible(true);
                        }}
                        title={
                            availableProjects.length === 0
                                ? "No available projects"
                                : "Add data to project"
                        }
                        disabled={availableProjects.length === 0}
                    >
                        <Icon.Plus />
                    </button>
                </div>
                <div className="px-4 text-secondary text-sm">
                    Removing data must be done from the project.
                </div>
            </div>
            {addToProjectVisible && (
                <div className="px-4">
                    <form.ArrayField name="projects">
                        {(field) => {
                            return (
                                <div className="flex gap-4">
                                    <select
                                        className="input-basic"
                                        value={selectedProjectId}
                                        onChange={(e) =>
                                            setSelectedProjectId(e.target.value)
                                        }
                                    >
                                        <option value="" disabled>
                                            Select a project
                                        </option>
                                        {availableProjects.map((project) => (
                                            <option
                                                key={uuidToString(
                                                    project.Project.Id,
                                                )}
                                                value={uuidToString(
                                                    project.Project.Id,
                                                )}
                                            >
                                                {project.Project.Label}
                                            </option>
                                        ))}
                                    </select>
                                    <div className="flex gap-2">
                                        <button
                                            type="button"
                                            className="btn-submit"
                                            onMouseDown={(e) => {
                                                if (
                                                    e.button !==
                                                    MouseButton.Primary
                                                ) {
                                                    return;
                                                }
                                                if (selectedProjectId === "") {
                                                    return;
                                                }
                                                field.pushValue({
                                                    Project: selectedProjectId,
                                                    Label: undefined,
                                                    IncludeChildren: true,
                                                });
                                                setSelectedProjectId("");
                                                setAddProjectVisible(false);
                                            }}
                                            disabled={selectedProjectId === ""}
                                        >
                                            Add
                                        </button>
                                        <button
                                            type="button"
                                            className="btn-cancel"
                                            onMouseDown={(e) => {
                                                if (
                                                    e.button !==
                                                    MouseButton.Primary
                                                ) {
                                                    return;
                                                }
                                                setAddProjectVisible(false);
                                                setSelectedProjectId("");
                                            }}
                                        >
                                            Cancel
                                        </button>
                                    </div>
                                </div>
                            );
                        }}
                    </form.ArrayField>
                </div>
            )}
            {memberIds.length === 0 && !addToProjectVisible ? (
                <ProjectsEmpty />
            ) : (
                <ProjectTable
                    form={form}
                    dataProjects={dataProjects}
                    userProjects={userProjects}
                    users={users}
                />
            )}
        </div>
    );
}

function ProjectsEmpty() {
    return (
        <div className="px-4">
            <p>Data does not belong to any projects</p>
            <p>
                Click the <Icon.Plus className="inline" /> button above to add
                it to one.
            </p>
        </div>
    );
}

interface ProjectTableProps {
    form: DataFormApi;
    dataProjects: DataProjectResources[];
    userProjects: ProjectWithUserPermission[];
    users: User[];
}
function ProjectTable({
    form,
    dataProjects,
    userProjects,
    users,
}: ProjectTableProps) {
    return (
        <table
            className={
                "[&_tr>td:first-child]:pl-4 [&_tr>td:last-child]:pr-4 \
                border-separate border-spacing-2 table-std"
            }
        >
            <thead>
                <tr>
                    <th>Project</th>
                    <th>Label</th>
                    <th>Include children?</th>
                    <th>Added by</th>
                    <th></th>
                </tr>
            </thead>
            <tbody>
                <form.ArrayField name="projects">
                    {(field) =>
                        field.value.map(({ Project: project_id }, idx) => {
                            const project = userProjects.find(
                                (project) =>
                                    uuidToString(project.Project.Id) ===
                                    project_id,
                            );
                            if (project === undefined) {
                                throw new Error("invalid project id");
                            }
                            return (
                                <tr key={project_id}>
                                    <td>{project.Project.Label}</td>
                                    <td>
                                        <form.Field
                                            name={`projects[${idx}].Label`}
                                        >
                                            {(labelField) => {
                                                return (
                                                    <input
                                                        type="text"
                                                        className="input-basic"
                                                        value={
                                                            labelField.value ||
                                                            ""
                                                        }
                                                        onChange={(e) => {
                                                            labelField.handleChange(
                                                                e.target.value.trimStart(),
                                                            );
                                                        }}
                                                    />
                                                );
                                            }}
                                        </form.Field>
                                    </td>
                                    <td>
                                        <form.Field
                                            name={`projects[${idx}].IncludeChildren`}
                                        >
                                            {(field) => (
                                                <label>
                                                    <input
                                                        type="checkbox"
                                                        className="inbput-basic"
                                                        checked={field.value}
                                                        onChange={(e) => {
                                                            field.handleChange(
                                                                e.target
                                                                    .checked,
                                                            );
                                                        }}
                                                    />
                                                    <span className="sr-only">
                                                        Include children
                                                    </span>
                                                </label>
                                            )}
                                        </form.Field>
                                    </td>
                                    <td>
                                        <span className="text-secondary">
                                            (you)
                                        </span>
                                    </td>
                                    <td>
                                        <button
                                            type="button"
                                            className="btn-cmd"
                                            onMouseDown={(e) => {
                                                if (
                                                    e.button !==
                                                    MouseButton.Primary
                                                ) {
                                                    return;
                                                }
                                                form.removeFieldValue(
                                                    "projects",
                                                    idx,
                                                );
                                            }}
                                            title="Do not add data to project"
                                        >
                                            <Icon.Minus />
                                        </button>
                                    </td>
                                </tr>
                            );
                        })
                    }
                </form.ArrayField>
                {dataProjects.map((project) => {
                    const creator = users.find(
                        (user) => user.Id === project.MembershipCreator,
                    );
                    if (creator === undefined) {
                        throw new Error("invalid creator");
                    }
                    return (
                        <tr key={uuidToString(project.Project.Id)}>
                            <td>{project.Project.Label}</td>
                            <td>
                                {project.Label ? (
                                    project.Label
                                ) : (
                                    <span className="text-secondary">
                                        (no label)
                                    </span>
                                )}
                            </td>
                            <td>-</td>
                            <td>{creator.Name || creator.Email}</td>
                            <td></td>
                        </tr>
                    );
                })}
            </tbody>
        </table>
    );
}
