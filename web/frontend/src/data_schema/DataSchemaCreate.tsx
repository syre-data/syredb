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
                    Defines the columns of a table. Used to describe data types
                    using table storage.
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

interface SchemaColumn {
    id: number;
    label: string;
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
                run: ({ value }) =>
                    value.columns.some((column) => column.label.trim() !== "")
                        ? undefined
                        : "Schema must have at least one column",
            },
        ],
        onSubmit: async ({ value, createErrorMap }) => {
            const fields: DataSchemaField[] = value.columns
                .filter((column) => column.label.trim() !== "")
                .map((column, index) => ({
                    Label: column.label.trim(),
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

const INVALID_LABEL_ERROR =
    "Label can only contain letters, numbers, hyphens (-), and underscores (_)";

function DataSchemaCreate({ className, ...props }: ComponentProps<"form">) {
    const LABEL_PATTERN = /^[ \w_\-]+$/;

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
        // add a new column if the last one's label is valid
        if (
            index === columns.length - 1 &&
            normalizedLabel !== "" &&
            LABEL_PATTERN.test(normalizedLabel) &&
            !columns
                .slice(0, -1)
                .some((column) => column.label.trim() === normalizedLabel)
        ) {
            form.pushFieldValue("columns", {
                id: nextColumnId.current++,
                label: "",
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
                                    const label = value.trim();
                                    if (label.length === 0) {
                                        return "Label must be set";
                                    }
                                    if (
                                        dataSchemas.some(
                                            (schema) => schema.Label === label,
                                        )
                                    ) {
                                        return "Label already exists";
                                    }
                                    if (!LABEL_PATTERN.test(label)) {
                                        return INVALID_LABEL_ERROR;
                                    }
                                    return undefined;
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
                                        aria-invalid={!field.meta.isValid}
                                        onChange={(e) =>
                                            field.handleChange(
                                                e.target.value.trimStart(),
                                            )
                                        }
                                        onBlur={field.handleBlur}
                                    />
                                    <FormInputError
                                        errors={field.meta.errors}
                                    />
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
                                            common.data_schema_cardinality_string_to_variant(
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
                    <div
                        className={
                            "grid grid-cols-[repeat(3,min-content)_auto_auto] gap-x-4 gap-y-2"
                        }
                    >
                        <div
                            className={
                                "grid col-span-full grid-cols-subgrid \
                                        py-1 font-semibold bg-gray-200 dark:bg-gray-700 \
                                        rounded-t"
                            }
                        >
                            <div className="col-1 text-center px-2">#</div>
                            <div className="col-2">Name</div>
                            <div className="col-3">Type</div>
                            <div className="col-4">Description</div>
                            <div className="col-5 text-center px-2"></div>
                        </div>
                        <ol className="contents">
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
                        </ol>
                    </div>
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

interface ColumnSchemaProps extends ComponentProps<"li"> {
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
        <li
            className={`grid col-span-full grid-cols-subgrid \
                not-last:border-b border-gray-200 dark:border-gray-600 not-last:pb-2 \
                ${className}`}
            {...props}
        >
            <div className="col-1 text-center">
                <span className="align-middle">{index + 1}</span>
            </div>
            <div className="col-2">
                <form.Field
                    name={`columns[${index}].label`}
                    validators={[
                        {
                            triggers: ["change"],
                            watchFields: ["columns"],
                            run: ({ value }) => {
                                const label = value.trim();
                                if (label === "") {
                                    return undefined;
                                }
                                if (!/^[\w_]+$/.test(label)) {
                                    return INVALID_LABEL_ERROR;
                                }
                                const duplicate = form
                                    .getFieldValue("columns")
                                    .some(
                                        (column, columnIndex) =>
                                            columnIndex !== index &&
                                            column.label.trim() === label,
                                    );
                                return duplicate
                                    ? "Column labels must be unique"
                                    : undefined;
                            },
                        },
                    ]}
                >
                    {(field) => (
                        <>
                            <label
                                htmlFor={`column[${schema.id}][label]`}
                                className="sr-only"
                            >
                                Column label
                            </label>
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
                                    field.handleChange(label);
                                    onChangeLabel(index, label);
                                }}
                                onBlur={field.handleBlur}
                            />
                            <FormInputError errors={field.meta.errors} />
                        </>
                    )}
                </form.Field>
            </div>
            <div className="col-3">
                <form.Field name={`columns[${index}].dtype`}>
                    {(field) => (
                        <>
                            <label
                                htmlFor={`column[${schema.id}][dtype]`}
                                className="sr-only"
                            >
                                Data type
                            </label>
                            <select
                                id={`column[${schema.id}][dtype]`}
                                name={field.name}
                                title="Column data type"
                                className="input-basic"
                                value={field.value}
                                onChange={(e) => {
                                    const value =
                                        common.data_type_string_to_variant(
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
                        </>
                    )}
                </form.Field>
            </div>
            <div className="col-4">
                <form.Field name={`columns[${index}].description`}>
                    {(field) => (
                        <>
                            <label
                                htmlFor={`column[${schema.id}][description]`}
                                className="sr-only"
                            >
                                Field description
                            </label>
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
                        </>
                    )}
                </form.Field>
            </div>
            <div className="col-5">
                <button
                    type="button"
                    onMouseDown={remove}
                    className="btn-cmd align-middle"
                >
                    <icon.Trash />
                </button>
            </div>
        </li>
    );
}
