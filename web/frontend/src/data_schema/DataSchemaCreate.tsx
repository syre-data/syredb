import type { ComponentProps, MouseEvent, SubmitEvent } from "react";
import { Suspense, useContext, useRef } from "react";
import { Navigate, useNavigate } from "react-router";
import * as common from "@/common";
import data_service from "@/service/data.service";
import icon from "@/icon";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Loading, StandardError } from "@/components";
import { Context } from "@/AppStateContext";
import {
    DataSchemaCardinalityMultiple,
    DataSchemaCardinalitySingle,
    DbPermissionDataSchemaCreate,
    ValueTypeBoolean,
    ValueTypeFloat,
    ValueTypeInt,
    ValueTypeString,
    ValueTypeTimestamp,
    ValueTypeUint,
    type DataSchemaCardinality,
    type DataSchemaCreate,
    type DataSchemaField,
    type ValueType,
} from "@/types";
import Icon from "@/icon";
import { FormInputError } from "@/components/Error";
import { useForm } from "@tanstack/react-form";

export default function () {
    const ctx = useContext(Context);
    const user = ctx.user;
    const canCreateSchema = common.hasDbPermission(
        DbPermissionDataSchemaCreate,
        user.DbPermissions,
    );
    if (!canCreateSchema) {
        console.debug("insufficient permissions to create data schemas");
        return <Navigate to="/" replace />;
    }

    return (
        <main>
            <div>
                <div className="flex gap-2 items-center px-4 text-xl font-bold pt-2">
                    <Icon.Columns />
                    <h1>Create data schema</h1>
                </div>
                <div className="text-secondary text-sm px-4">
                    Defines the columns of a table for data types.
                </div>
            </div>
            <ErrorBoundary FallbackComponent={DataSchemaCreateError}>
                <Suspense fallback={<Loading />}>
                    <DataSchemaCreate className="pt-4" />
                </Suspense>
            </ErrorBoundary>
        </main>
    );
}

function DataSchemaCreateError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load resources"}
        />
    );
}

export function validateColumnLabel(label: string, others?: string[]) {
    const LABEL_PATTERN_START = /^[\p{L}_]/u;
    const LABEL_PATTERN_END = /[\p{L}\p{N}_]$/u;
    const LABEL_PATTERN_INTERIOR = /[\p{L}\d_\- ]+/u;

    if (label.length === 0) {
        return common.LABEL_ERROR_EMPTY;
    }
    if (others && others.some((other) => other.trim() === label)) {
        return common.LABEL_ERROR_ALREADY_EXISTS;
    }
    if (!LABEL_PATTERN_START.test(label[0]!)) {
        return "Label must begin with a letter or underscore (_)";
    }
    if (!LABEL_PATTERN_END.test(label[-1]!)) {
        return "Label must end with a letter, number, hyphen (-), or underscore (_)";
    }
    if (!LABEL_PATTERN_INTERIOR.test(label)) {
        return "Label can only contain letters, numbers, hyphens (-), underscores (_), and spaces";
    }
    return undefined;
}

function columnLabelToKey(label: string): string {
    const MAX_BYTES = 63;
    let key = label.toLocaleLowerCase();
    key = key.replaceAll(/[^\p{L}\p{N}]/gu, "_");

    const encoder = new TextEncoder();
    let byteLength = 0;
    let characterEnd = 0;
    for (const character of key) {
        const characterLength = encoder.encode(character).length;
        if (byteLength + characterLength > MAX_BYTES) {
            break;
        }
        byteLength += characterLength;
        characterEnd += character.length;
    }

    return key.slice(0, characterEnd);
}

interface SchemaColumn {
    id: number;
    label: string;
    key: string;
    dtype: ValueType;
    description: string;
}

interface DataSchemaFormValues {
    label: string;
    cardinality: DataSchemaCardinality;
    description: string;
    columns: SchemaColumn[];
}

function useDataSchemaForm() {
    const queryClient = useQueryClient();
    const navigate = useNavigate();
    const defaultValues: DataSchemaFormValues = {
        label: "",
        cardinality: DataSchemaCardinalityMultiple,
        description: "",
        columns: [
            {
                id: 0,
                label: "",
                key: "",
                dtype: ValueTypeString,
                description: "",
            },
        ],
    };
    return useForm({
        defaultValues,
        validators: [
            {
                triggers: [],
                run: ({ value }) => {
                    if (
                        value.columns.every(
                            (column) => column.label.trim() === "",
                        )
                    ) {
                        return "Schema must have at least one column";
                    }

                    const keys = value.columns
                        .filter((col) => col.label !== "")
                        .map((col) => col.key);
                    keys.sort();
                    for (let idx = 0; idx < keys.length - 1; idx++) {
                        if (keys[idx] === keys[idx + 1]) {
                            return "Duplicate keys exist";
                        }
                    }

                    return undefined;
                },
            },
            {
                triggers: ["change"],
                run: ({ value, createErrorMap }) => {
                    const errors = createErrorMap({});
                    const keys = value.columns
                        .filter((col) => col.label !== "")
                        .map((col) => col.key);
                    for (let idx = 0; idx < keys.length - 1; idx++) {
                        for (let jdx = idx + 1; jdx < keys.length; jdx++) {
                            if (keys[idx] === keys[jdx]) {
                                errors.addFieldError(
                                    `columns[${idx}].key`,
                                    "Duplicate key",
                                );
                                errors.addFieldError(
                                    `columns[${jdx}].key`,
                                    "Duplicate key",
                                );
                            }
                        }
                    }

                    return errors;
                },
            },
        ],
        onSubmit: async ({ value, createErrorMap }) => {
            const fields: DataSchemaField[] = value.columns
                .filter((column) => column.label.trim() !== "")
                .map((column, index) => ({
                    Label: column.label.trim(),
                    Key: column.key,
                    DType: column.dtype,
                    Required: false,
                    Nullable: false,
                    Index: index,
                    Description: column.description,
                }));
            const dataSchema = {
                Cardinality: value.cardinality,
                Schema: fields,
                Label: value.label.trim(),
                Description: value.description.trim(),
            } satisfies DataSchemaCreate;

            try {
                await data_service.dataSchemaCreate(dataSchema);
                queryClient.invalidateQueries({
                    queryKey: [common.QUERY_KEY_DATA_SCHEMA],
                });
                navigate(-1);
            } catch (error) {
                console.error(error);
                return createErrorMap({
                    form:
                        error instanceof Error ? error.message : String(error),
                });
            }
        },
    });
}

type DataSchemaForm = ReturnType<typeof useDataSchemaForm>;

function DataSchemaCreate({ className, ...props }: ComponentProps<"form">) {
    const { data: dataSchemas } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_SCHEMAS],
        queryFn: data_service.dataSchemasGetAll,
    });
    const navigate = useNavigate();
    const nextColumnId = useRef(1);
    const form = useDataSchemaForm();

    function add_column(e: MouseEvent<HTMLButtonElement>) {
        if (e.button != common.MouseButton.Primary) {
            return;
        }

        form.pushFieldValue("columns", {
            id: nextColumnId.current++,
            label: "",
            key: "",
            dtype: ValueTypeString,
            description: "",
        });
    }

    function remove_column(index: number) {
        form.removeFieldValue("columns", index);
    }

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button != common.MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    function onColumnLabelChange(index: number, label: string) {
        const columns = form.getFieldValue("columns");
        const normalizedLabel = label.trim();
        // TODO: Automatically adding a column triggers the empty label validation on it.
        // add a new column if the last one's label is valid
        if (
            index === columns.length - 1 &&
            normalizedLabel !== "" &&
            common.LABEL_PATTERN.test(normalizedLabel) &&
            !columns
                .slice(0, -1)
                .some((column) => column.label.trim() === normalizedLabel)
        ) {
            form.pushFieldValue("columns", {
                id: nextColumnId.current++,
                label: "",
                key: "",
                dtype: ValueTypeString,
                description: "",
            });
        }
    }

    async function createDataSchema(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    return (
        <form
            id="schema-form"
            onSubmit={createDataSchema}
            className={`flex flex-col gap-2 px-4 ${className ?? ""}`}
            {...props}
        >
            <div className="flex flex-col gap-2">
                <div className="grid grid-cols-[min-content_min-content] gap-x-4 gap-y-2">
                    <form.Field
                        name="label"
                        validators={[
                            {
                                triggers: ["change"],
                                run: ({ value }) => {
                                    return common.validateLabel(
                                        value.trim(),
                                        dataSchemas.map(
                                            (schema) => schema.Label,
                                        ),
                                    );
                                },
                            },
                        ]}
                    >
                        {(field) => (
                            <label className="contents">
                                <span className="col-1 font-semibold">
                                    Schema name
                                </span>
                                <div className="col-2">
                                    <input
                                        type="text"
                                        id="label"
                                        name={field.name}
                                        placeholder="Data schema name"
                                        className="input-basic w-full"
                                        value={field.value}
                                        aria-invalid={field.errors.length > 0}
                                        onChange={(e) =>
                                            field.handleChange(
                                                e.target.value.trimStart(),
                                            )
                                        }
                                        onBlur={field.handleBlur}
                                        maxLength={128}
                                    />
                                    <FormInputError errors={field.errors} />
                                </div>
                            </label>
                        )}
                    </form.Field>
                    <form.Field name="cardinality">
                        {(field) => (
                            <label className="contents">
                                <div className="col-1 text-nowrap flex items-center gap-2">
                                    <span className="font-semibold">
                                        Cardinality
                                    </span>
                                    <icon.Question title="Can each field contain multiple values or only a single entry?" />
                                </div>
                                <select
                                    id="cardinality"
                                    name={field.name}
                                    aria-label="Cardinality"
                                    className="col-2 input-basic"
                                    value={field.value}
                                    onChange={(e) => {
                                        const value =
                                            common.dataSchemaCardinalityStringToVariant(
                                                e.target.value,
                                            );
                                        if (value === undefined) {
                                            throw new Error(
                                                `invalid cardinality: ${e.target.value}`,
                                            );
                                        }
                                        field.handleChange(value);
                                    }}
                                >
                                    <option
                                        value={DataSchemaCardinalityMultiple}
                                    >
                                        Multiple
                                    </option>
                                    <option value={DataSchemaCardinalitySingle}>
                                        Single
                                    </option>
                                </select>
                            </label>
                        )}
                    </form.Field>
                    <form.Field name="description">
                        {(field) => (
                            <label className="contents">
                                <span className="col-1 font-semibold">
                                    Description
                                </span>
                                <textarea
                                    id="description"
                                    name={field.name}
                                    cols={80}
                                    placeholder="Description"
                                    className="col-2 input-basic"
                                    value={field.value}
                                    onChange={(e) =>
                                        field.handleChange(e.target.value)
                                    }
                                ></textarea>
                            </label>
                        )}
                    </form.Field>
                </div>
                <div className="py-4 text-gray-200 dark:text-gray-600">
                    <hr />
                </div>
                <div>
                    <div className="flex gap-2 items-center pb-2">
                        <h2 className="text-lg font-bold">Columns</h2>
                        <div>
                            <button
                                type="button"
                                onMouseDown={add_column}
                                className="btn-action"
                            >
                                <icon.Plus />
                                Add column
                            </button>
                        </div>
                    </div>
                    <table className="table-std">
                        <caption className="sr-only">
                            Data schema columns
                        </caption>
                        <thead>
                            <tr className="bg-gray-200 font-semibold dark:bg-gray-700">
                                <th scope="col" className="py-1 text-center">
                                    #
                                </th>
                                <th scope="col" className="py-1">
                                    Label
                                </th>
                                <th scope="col" className="py-1">
                                    Key
                                </th>
                                <th scope="col" className="py-1">
                                    Type
                                </th>
                                <th scope="col" className="py-1">
                                    Description
                                </th>
                                <th scope="col" className="py-1">
                                    <span className="sr-only">Actions</span>
                                </th>
                            </tr>
                        </thead>
                        <tbody>
                            <form.ArrayField name="columns">
                                {(columns) =>
                                    columns.value.map((column, index) => (
                                        <ColumnSchema
                                            key={column.id}
                                            form={form}
                                            index={index}
                                            schema={column}
                                            onRemove={remove_column}
                                            onChangeLabel={onColumnLabelChange}
                                            className=""
                                        />
                                    ))
                                }
                            </form.ArrayField>
                        </tbody>
                    </table>
                </div>
            </div>
            <form.Subscribe selector={(state) => state.errors}>
                {(errors) => <FormInputError errors={errors} />}
            </form.Subscribe>
            <div className="flex gap-2 justify-end pt-4">
                <div>
                    <form.Subscribe selector={(state) => state.isSubmitting}>
                        {(isSubmitting) => (
                            <button
                                type="button"
                                className="btn-cancel"
                                onMouseDown={cancel}
                                disabled={isSubmitting}
                            >
                                Cancel
                            </button>
                        )}
                    </form.Subscribe>
                </div>
                <div>
                    <form.Subscribe
                        selector={(state) =>
                            state.isSubmitting || !state.canSubmit
                        }
                    >
                        {(disabled) => (
                            <button
                                type="submit"
                                className="btn-submit flex gap-2 items-center"
                                disabled={disabled}
                            >
                                <Icon.Save />
                                Save
                            </button>
                        )}
                    </form.Subscribe>
                </div>
            </div>
        </form>
    );
}

interface ColumnSchemaProps extends ComponentProps<"tr"> {
    form: DataSchemaForm;
    index: number;
    schema: SchemaColumn;
    onRemove: (index: number) => void;
    onChangeLabel: (index: number, label: string) => void;
}
function ColumnSchema({
    form,
    index,
    schema,
    onRemove,
    onChangeLabel,
    className,
    ...props
}: ColumnSchemaProps) {
    function remove(e: MouseEvent<HTMLButtonElement>) {
        if (e.button != common.MouseButton.Primary) {
            return;
        }

        onRemove(index);
    }

    return (
        <tr className={className} {...props}>
            <th scope="row" className="text-center">
                {index + 1}
            </th>
            <td>
                <form.Field
                    name={`columns[${index}].label`}
                    validators={[
                        {
                            triggers: ["change"],
                            run: ({ value }) => {
                                const others = form
                                    .getFieldValue("columns")
                                    .filter((_, idx) => idx !== index)
                                    .map((col) => col.label);
                                return validateColumnLabel(
                                    value.trimStart(),
                                    others,
                                );
                            },
                        },
                    ]}
                    listeners={[
                        {
                            triggers: ["change"],
                            run: ({ value }) => {
                                const key = columnLabelToKey(value);
                                form.setFieldValue(
                                    `columns[${index}].key`,
                                    key,
                                    {
                                        markAsTouched: false,
                                        markAsDirty: false,
                                    },
                                );
                            },
                        },
                    ]}
                >
                    {(field) => (
                        <label>
                            <span className="sr-only">Column label</span>
                            <input
                                type="text"
                                id={`column[${schema.id}][label]`}
                                name={field.name}
                                placeholder="Label"
                                title="Column label"
                                className="input-basic"
                                value={field.value}
                                aria-invalid={!field.meta.isValid}
                                onChange={(e) => {
                                    const label = e.target.value.trimStart();
                                    onChangeLabel(index, label);
                                    field.handleChange(label);
                                }}
                                onBlur={field.handleBlur}
                                maxLength={128}
                            />
                            <FormInputError errors={field.errors} />
                        </label>
                    )}
                </form.Field>
            </td>
            <td>
                <form.Field name={`columns[${index}].key`}>
                    {(field) => {
                        return (
                            <label>
                                <span className="sr-only">Column key</span>
                                <input
                                    type="text"
                                    aria-label={`Key for column ${index + 1}`}
                                    className="input-basic w-full text-secondary"
                                    value={field.value}
                                    readOnly
                                />
                                <FormInputError errors={field.errors} />
                            </label>
                        );
                    }}
                </form.Field>
            </td>
            <td>
                <form.Field name={`columns[${index}].dtype`}>
                    {(field) => (
                        <label>
                            <span className="sr-only">Data type</span>
                            <select
                                id={`column[${schema.id}][dtype]`}
                                name={field.name}
                                title="Column data type"
                                className="input-basic"
                                value={field.value}
                                onChange={(e) => {
                                    const value =
                                        common.dataTypeStringToVariant(
                                            e.target.value,
                                        );
                                    if (value === undefined) {
                                        throw new Error(
                                            `invalid data type: ${e.target.value}`,
                                        );
                                    }
                                    field.handleChange(value);
                                }}
                            >
                                <option value={ValueTypeString}>String</option>
                                <option value={ValueTypeInt}>Int</option>
                                <option value={ValueTypeUint}>Uint</option>
                                <option value={ValueTypeFloat}>Float</option>
                                <option value={ValueTypeBoolean}>
                                    Boolean
                                </option>
                                <option value={ValueTypeTimestamp}>
                                    Timestamp
                                </option>
                            </select>
                        </label>
                    )}
                </form.Field>
            </td>
            <td>
                <form.Field name={`columns[${index}].description`}>
                    {(field) => (
                        <label>
                            <span className="sr-only">Field description</span>
                            <textarea
                                id={`column[${schema.id}][description]`}
                                name={field.name}
                                title="Field description"
                                placeholder="Field description"
                                className="input-basic h-8 w-full"
                                value={field.value}
                                onChange={(e) =>
                                    field.handleChange(e.target.value)
                                }
                            ></textarea>
                        </label>
                    )}
                </form.Field>
            </td>
            <td>
                <button
                    type="button"
                    onMouseDown={remove}
                    className="btn-cmd align-middle"
                    aria-label={`Remove column ${index + 1}`}
                >
                    <icon.Trash />
                </button>
            </td>
        </tr>
    );
}
