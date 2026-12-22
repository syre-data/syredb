import type { MouseEvent, SubmitEvent } from "react";
import { Suspense, useContext, useRef } from "react";
import { redirect, useNavigate } from "react-router";
import * as common from "@/common";
import icon from "@/icon";
import { useSuspenseQuery } from "@tanstack/react-query";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Loading, StandardError } from "@/components";
import dataService from "@/service/data.service";
import * as uuid from "uuid";
import {
    DataSourceCardinalitySingle,
    DataStorageFiles,
    DataStorageTable,
    DbPermissionDataTypeCreate,
    type DataSchema,
    type DataSourceCardinality,
    type DataStorage,
    type DataTypeSourceCreate,
} from "@/types";
import Icon from "@/icon";
import { Context } from "@/AppStateContext";
import { toast } from "sonner";
import { useForm } from "@tanstack/react-form";
import { FormInputError } from "@/components/Error";
import {
    DataSourceCardinalityFormToggle,
    DataStorageFormToggle,
} from "./DataStorage";

export default function () {
    const ctx = useContext(Context);
    if (
        !common.hasDbPermission(
            DbPermissionDataTypeCreate,
            ctx.user.DbPermissions,
        )
    ) {
        toast.warning("You don't have permission to create new data types");
        redirect("/data-type");
    }

    return (
        <div>
            <div className="px-4 pt-2 flex gap-2 items-center text-xl font-bold">
                <Icon.Data />
                <h1>Create data type</h1>
            </div>
            <ErrorBoundary FallbackComponent={DataTypeCreateError}>
                <Suspense fallback={<Loading />}>
                    <DataTypeCreate />
                </Suspense>
            </ErrorBoundary>
        </div>
    );
}

function DataTypeCreateError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load resources"}
        />
    );
}

interface DataTypeSourceInput {
    id: number;
    label: string;
    cardinality: DataSourceCardinality;
    required: boolean;
    description: string;
    mediaTypes: string;
}

interface DataTypeFormValues {
    label: string;
    description: string;
    storage: DataStorage;
    schema: string;
    sources: DataTypeSourceInput[];
}

function useFormDataTypeCreate(dataSchemas: DataSchema[]) {
    const navigate = useNavigate();
    const defaultValues: DataTypeFormValues = {
        label: "",
        description: "",
        storage: DataStorageTable,
        schema: "",
        sources: [
            {
                id: 0,
                label: "",
                cardinality: DataSourceCardinalitySingle,
                required: true,
                description: "",
                mediaTypes: "",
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
                        value.storage === DataStorageTable &&
                        !dataSchemas.some(
                            (schema) => schema.Id.toString() === value.schema,
                        )
                    ) {
                        return "Select a valid data schema";
                    }

                    if (
                        value.storage === DataStorageFiles &&
                        value.sources.length === 0
                    ) {
                        return "Add at least one source";
                    }

                    return undefined;
                },
            },
        ],
        onSubmit: async ({ value, createErrorMap }) => {
            const label = value.label.trim();
            const description = value.description.trim();
            let createFn;
            if (value.storage === DataStorageTable) {
                createFn = dataService.dataTypeCreateTable(
                    label,
                    description,
                    uuid.parse(value.schema),
                );
            } else {
                const sources: DataTypeSourceCreate[] = value.sources.map(
                    (source) => ({
                        Cardinality: source.cardinality,
                        Required: source.required,
                        Label: source.label.trim(),
                        Description: source.description.trim(),
                        MediaTypes: source.mediaTypes
                            .split(",")
                            .map((mediaType) => mediaType.trim())
                            .filter((mediaType) => mediaType.length > 0),
                    }),
                );
                createFn = dataService.dataTypeCreateFiles(
                    label,
                    description,
                    sources,
                );
            }

            return createFn
                .then(() => {
                    toast.success("Data type created");
                    navigate(-1);
                })
                .catch((error) => {
                    console.error(error);
                    return createErrorMap({
                        form:
                            error instanceof Error
                                ? error.message
                                : String(error),
                    });
                });
        },
    });
}

type DataTypeForm = ReturnType<typeof useFormDataTypeCreate>;

function DataTypeCreate() {
    const { data: dataTypes } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });
    const { data: dataSchemas } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_SCHEMAS],
        queryFn: dataService.dataSchemasGetAll,
    });
    const navigate = useNavigate();
    const nextSourceId = useRef(1);
    const form = useFormDataTypeCreate(dataSchemas);

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    function addSource(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }

        form.pushFieldValue("sources", {
            id: nextSourceId.current++,
            label: "",
            cardinality: DataSourceCardinalitySingle,
            required: true,
            description: "",
            mediaTypes: "",
        });
    }

    function removeSource(index: number, e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }

        form.removeFieldValue("sources", index);
    }

    async function onSubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    return (
        <form className="flex flex-col gap-4" onSubmit={onSubmit}>
            <form.Subscribe selector={(state) => state.errors}>
                {(errors) => (
                    <div className="px-4">
                        <FormInputError errors={errors} />
                    </div>
                )}
            </form.Subscribe>
            <div className="px-4 pt-2 flex flex-col gap-2">
                <form.Field
                    name="label"
                    validators={[
                        {
                            triggers: ["change"],
                            run: ({ value }) => {
                                const others = dataTypes.map(
                                    (dtype) => dtype.Label,
                                );
                                return common.validateLabel(
                                    value.trim(),
                                    others,
                                );
                            },
                        },
                    ]}
                >
                    {(field) => (
                        <div>
                            <label>
                                <span className="block font-semibold">
                                    Label
                                </span>
                                <input
                                    type="text"
                                    id="label"
                                    name={field.name}
                                    className="input-basic"
                                    placeholder="Label"
                                    value={field.value}
                                    onChange={(e) =>
                                        field.handleChange(
                                            e.target.value.trimStart(),
                                        )
                                    }
                                    onBlur={field.handleBlur}
                                    aria-invalid={field.errors.length > 0}
                                    required
                                />
                            </label>
                            <FormInputError
                                errors={field.errors}
                                className="pt-1"
                            />
                        </div>
                    )}
                </form.Field>
                <form.Field name="description">
                    {(field) => (
                        <label>
                            <span className="block font-semibold">
                                Description
                            </span>
                            <textarea
                                id="description"
                                name={field.name}
                                className="input-basic"
                                placeholder="Description"
                                value={field.value}
                                onChange={(e) =>
                                    field.handleChange(e.target.value)
                                }
                            />
                        </label>
                    )}
                </form.Field>
                <legend className="font-semibold">Storage</legend>
                <form.Field name="storage">
                    {(field) => (
                        <DataStorageFormToggle
                            value={field.value}
                            onChange={field.handleChange}
                        />
                    )}
                </form.Field>
                <form.Subscribe selector={(state) => state.values.storage}>
                    {(storage) =>
                        storage === DataStorageTable ? (
                            <StorageTable
                                form={form}
                                dataSchemas={dataSchemas}
                            />
                        ) : (
                            <StorageFiles
                                form={form}
                                onAdd={addSource}
                                onRemove={removeSource}
                            />
                        )
                    }
                </form.Subscribe>
            </div>
            <div className="px-4 flex gap-2 justify-end">
                <form.Subscribe selector={(state) => state.isSubmitting}>
                    {(isSubmitting) => (
                        <>
                            <button
                                type="button"
                                className="btn-cancel"
                                onMouseDown={cancel}
                                disabled={isSubmitting}
                            >
                                Cancel
                            </button>
                            <button
                                type="submit"
                                className="btn-submit flex gap-2 items-center"
                                disabled={isSubmitting}
                            >
                                <Icon.Save />
                                Save
                            </button>
                        </>
                    )}
                </form.Subscribe>
            </div>
        </form>
    );
}

interface StorageTableProps {
    form: DataTypeForm;
    dataSchemas: DataSchema[];
}
function StorageTable({ form, dataSchemas }: StorageTableProps) {
    return (
        <form.Field
            name="schema"
            validators={[
                {
                    triggers: ["change"],
                    run: ({ value }) =>
                        dataSchemas.some(
                            (schema) => schema.Id.toString() === value,
                        )
                            ? undefined
                            : "Select a valid data schema",
                },
            ]}
        >
            {(field) => (
                <div>
                    <label>
                        <span className="block font-semibold">Data schema</span>
                        <select
                            id="storage[schema]"
                            name={field.name}
                            className="input-basic"
                            value={field.value}
                            onChange={(e) => field.handleChange(e.target.value)}
                            aria-invalid={field.errors.length > 0}
                            required
                        >
                            <option value="" disabled hidden>
                                Data schema
                            </option>
                            {dataSchemas.map((schema) => (
                                <option
                                    key={schema.Id.toString()}
                                    value={schema.Id.toString()}
                                >
                                    {schema.Label}
                                </option>
                            ))}
                        </select>
                    </label>
                    <FormInputError errors={field.errors} />
                </div>
            )}
        </form.Field>
    );
}

interface StorageFilesProps {
    form: DataTypeForm;
    onAdd: (e: MouseEvent<HTMLButtonElement>) => void;
    onRemove: (index: number, e: MouseEvent<HTMLButtonElement>) => void;
}
function StorageFiles({ form, onAdd, onRemove }: StorageFilesProps) {
    return (
        <fieldset>
            <div className="flex gap-2">
                <legend className="font-semibold font-lg">Sources</legend>
                <div>
                    <button
                        type="button"
                        className="btn-action"
                        title="Add source"
                        onMouseDown={onAdd}
                    >
                        <icon.Plus />
                        Add source
                    </button>
                </div>
            </div>
            <div
                className={
                    "relative grid gap-x-4 gap-y-2 pt-2\
            grid-cols-[max-content_minmax(0,2fr)_max-content_minmax(0,3fr)_repeat(3,max-content)]"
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
                    <div className="col-2">Label</div>
                    <div className="col-3">Required</div>
                    <div className="col-4">Description</div>
                    <div className="col-5 px-2">Cardinality</div>
                    <div className="col-6">File types</div>
                    <div className="col-7"></div>
                </div>
                <ol className="contents">
                    <form.ArrayField name="sources">
                        {(sources) =>
                            sources.value.map((source, index) => (
                                <li
                                    key={source.id}
                                    className="grid col-span-full grid-cols-subgrid group last:pb-2"
                                >
                                    <div className="col-1 text-center">
                                        <span className="align-middle">
                                            {index + 1}
                                        </span>
                                    </div>
                                    <form.Field
                                        name={`sources[${index}].label`}
                                        validators={[
                                            {
                                                triggers: ["change"],
                                                watchFields: ["sources"],
                                                run: ({ value }) => {
                                                    const others = form
                                                        .getFieldValue(
                                                            "sources",
                                                        )
                                                        .filter(
                                                            (_, idx) =>
                                                                idx !== index,
                                                        )
                                                        .map((src) =>
                                                            src.label.trim(),
                                                        );
                                                    return common.validateLabel(
                                                        value.trim(),
                                                        others,
                                                    );
                                                },
                                            },
                                        ]}
                                    >
                                        {(field) => (
                                            <div className="col-2">
                                                <label>
                                                    <span className="sr-only">
                                                        Name
                                                    </span>
                                                    <input
                                                        type="text"
                                                        id={`source[${source.id}][label]`}
                                                        name={field.name}
                                                        placeholder="Source label"
                                                        className="input-basic w-full"
                                                        value={field.value}
                                                        onChange={(e) =>
                                                            field.handleChange(
                                                                e.target.value.trimStart(),
                                                            )
                                                        }
                                                        onBlur={
                                                            field.handleBlur
                                                        }
                                                        aria-invalid={
                                                            field.errors
                                                                .length > 0
                                                        }
                                                        required
                                                    />
                                                </label>
                                                <FormInputError
                                                    errors={field.errors}
                                                />
                                            </div>
                                        )}
                                    </form.Field>
                                    <form.Field
                                        name={`sources[${index}].required`}
                                    >
                                        {(field) => (
                                            <label className="col-3 text-center">
                                                <span className="sr-only">
                                                    Required
                                                </span>
                                                <input
                                                    type="checkbox"
                                                    id={`source[${source.id}][required]`}
                                                    name={field.name}
                                                    className="input-basic"
                                                    checked={field.value}
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target.checked,
                                                        )
                                                    }
                                                />
                                            </label>
                                        )}
                                    </form.Field>
                                    <form.Field
                                        name={`sources[${index}].description`}
                                    >
                                        {(field) => (
                                            <label className="col-4">
                                                <span className="sr-only">
                                                    Description
                                                </span>
                                                <textarea
                                                    id={`source[${source.id}][description]`}
                                                    name={field.name}
                                                    className="input-basic h-8 w-full"
                                                    placeholder="Source description"
                                                    value={field.value}
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target.value,
                                                        )
                                                    }
                                                />
                                            </label>
                                        )}
                                    </form.Field>
                                    <form.Field
                                        name={`sources[${index}].cardinality`}
                                    >
                                        {(field) => (
                                            <div
                                            /*wraps inner to maintain height when error text is shown*/
                                            >
                                                <DataSourceCardinalityFormToggle
                                                    value={field.value}
                                                    onChange={
                                                        field.handleChange
                                                    }
                                                    className="col-5 px-2"
                                                />
                                            </div>
                                        )}
                                    </form.Field>
                                    <form.Field
                                        name={`sources[${index}].mediaTypes`}
                                    >
                                        {(field) => (
                                            <label
                                                className="col-6"
                                                title="Comma separated list of accepted media types (e.g. .jpg, .pdf, text/csv)"
                                            >
                                                <span className="sr-only">
                                                    Media types
                                                </span>
                                                <input
                                                    type="text"
                                                    id={`source[${source.id}][media_types]`}
                                                    name={field.name}
                                                    className="input-basic"
                                                    placeholder="Media types"
                                                    value={field.value}
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target.value,
                                                        )
                                                    }
                                                />
                                            </label>
                                        )}
                                    </form.Field>
                                    <div className="col-7">
                                        <button
                                            type="button"
                                            className="btn-cmd invisible group-hover:visible"
                                            onMouseDown={(e) =>
                                                onRemove(index, e)
                                            }
                                        >
                                            <icon.Trash />
                                        </button>
                                    </div>
                                </li>
                            ))
                        }
                    </form.ArrayField>
                </ol>
                <form.Subscribe
                    selector={(state) => state.values.sources.length}
                >
                    {(sourceCount) => (
                        <div
                            aria-hidden="true"
                            className="absolute inset-0 col-start-5 col-end-6 border border-gray-500 rounded pointer-events-none"
                            style={{ gridRow: `1 / span ${sourceCount + 1}` }}
                        />
                    )}
                </form.Subscribe>
            </div>
        </fieldset>
    );
}
