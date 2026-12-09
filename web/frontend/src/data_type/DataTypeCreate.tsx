import type { ChangeEvent, MouseEvent, SubmitEvent } from "react";
import { Suspense, useState } from "react";
import { useNavigate } from "react-router";
import * as common from "@/common";
import icon from "@/icon";
import { useSuspenseQuery } from "@tanstack/react-query";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Loading, StandardError } from "@/components";
import dataService from "@/service/data.service";
import * as uuid from "uuid";
import {
    DataSourceCardinalityMultiple,
    DataSourceCardinalitySingle,
    DataStorageExternal,
    DataStorageInternal,
    type DataSchema,
    type DataSourceCardinality,
    type DataStorage,
} from "@/types";
import Icon from "@/icon";

export default function () {
    return (
        <ErrorBoundary FallbackComponent={DataTypeCreateError}>
            <Suspense fallback={<Loading />}>
                <DataTypeCreate />
            </Suspense>
        </ErrorBoundary>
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
    storage: DataStorage;
}

function DataTypeCreate() {
    const { data: data_types } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });
    const { data: data_schemas } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DATA_SCHEMAS],
        queryFn: dataService.dataSchemasGetAll,
    });
    const navigate = useNavigate();

    const [storage, setStorage] = useState(DataStorageInternal);

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button != common.MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    async function create_data_type_storage_internal(
        data: FormData,
        label: string,
        description: string,
    ) {
        const schemaInput = document.getElementById(
            "storage[schema]",
        )! as HTMLSelectElement;

        const schema_str = data.get("storage[schema]")!.toString();
        if (!schema_str) {
            schemaInput.setCustomValidity("Data schema is required");
            return;
        }
        if (data_schemas.findIndex((s) => s.Id === schema_str) < 0) {
            schemaInput.setCustomValidity("Data schema does not exist");
            return;
        }
        const data_schema = uuid.parse(schema_str);

        await dataService
            .dataTypeCreateInternal(label, description, data_schema)
            .then((_id) => navigate(-1))
            .catch((err) => console.error(err));
    }

    async function create_data_type_storage_external(
        data: FormData,
        label: string,
        description: string,
    ) {
        const sourcePattern = RegExp("^source\\[(\\d+)\\]");
        const sources_idx: string[] = [];
        for (const [name, _] of data.entries()) {
            const matches = sourcePattern.exec(name);
            if (!matches) {
                continue;
            }
            const idx = matches[1]!;
            if (!sources_idx.includes(idx)) {
                sources_idx.push(idx);
            }
        }
        console.debug(sources_idx);

        const sources = [];
        for (const idx of sources_idx) {
            const key = `source[${idx}]`;
            const label = data.get(`${key}[label]`)!.toString().trim();
            const cardinality_str = data.get(`${key}[cardinality]`)!.toString();
            const required = !!data.get(`${key}[required]`);
            const description = data
                .get(`${key}[description]`)!
                .toString()
                .trim();
            const media_types = data
                .get(`${key}[media_types]`)!
                .toString()
                .split(",")
                .map((ext) => ext.trim())
                .filter((ext) => ext.length > 0);

            let cardinality: DataSourceCardinality;
            switch (cardinality_str) {
                case DataSourceCardinalitySingle:
                    cardinality = DataSourceCardinalitySingle;
                    break;
                case DataSourceCardinalityMultiple:
                    cardinality = DataSourceCardinalityMultiple;
                    break;
                default:
                    const input = document.getElementById(
                        `${key}[cardinality]`,
                    )! as HTMLFieldSetElement;
                    input.setCustomValidity("Invalid value");
                    return;
            }

            sources.push({
                Cardinality: cardinality,
                Required: required,
                Label: label,
                Description: description,
                MediaTypes: media_types,
            } satisfies ExternalSourceCreate);
        }

        dataService
            .dataTypeCreateExternal(label, description, sources)
            .then((_id) => navigate(-1))
            .catch((err) => console.error(err));
    }

    async function create_data_type(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();

        const labelInput = document.getElementById(
            "label",
        )! as HTMLInputElement;
        labelInput.setCustomValidity("");

        let data = new FormData(e.target);
        let label = data.get("label")!.toString().trim();
        let description = data.get("description")!.toString().trim();

        if (label.length === 0) {
            labelInput.setCustomValidity("Label must be set");
            return;
        }
        if (data_types.findIndex((type) => type.Label === label) > -1) {
            labelInput.setCustomValidity("Label already exists");
            return;
        }

        switch (storage) {
            case DataStorageInternal:
                await create_data_type_storage_internal(
                    data,
                    label,
                    description,
                );
                break;
            case DataStorageExternal:
                await create_data_type_storage_external(
                    data,
                    label,
                    description,
                );
                break;
            default:
                console.error(`Invalid data storage: ${storage}`);
                const input = document.getElementById(
                    "storage[internal]",
                )! as HTMLInputElement;
                input.setCustomValidity("Invalid value");
                return;
        }
    }

    return (
        <div>
            <div className="px-4 pt-2 flex gap-2 items-center text-xl font-bold">
                <Icon.Data />
                <h1>Create data type</h1>
            </div>
            <form className="flex flex-col gap-4" onSubmit={create_data_type}>
                <div className="px-4 pt-2 flex flex-col gap-2">
                    <div>
                        <label>
                            <span className="block font-semibold">Label</span>
                            <input
                                type="text"
                                id="label"
                                name="label"
                                className="input-basic"
                                placeholder="Label"
                                required
                            />
                        </label>
                    </div>
                    <div>
                        <label>
                            <span className="block font-semibold">
                                Description
                            </span>
                            <textarea
                                id="description"
                                name="description"
                                className="input-basic"
                                placeholder="Description"
                            ></textarea>
                        </label>
                    </div>
                    <div>
                        <fieldset className="flex gap-2">
                            <legend className="font-semibold">Storage</legend>
                            <label>
                                <input
                                    type="radio"
                                    id={`storage[internal]`}
                                    name={`storage`}
                                    value={DataStorageInternal}
                                    onChange={(_) =>
                                        setStorage(DataStorageInternal)
                                    }
                                    defaultChecked={
                                        storage === DataStorageInternal
                                    }
                                    className="input-basic"
                                />
                                <span className="pl-2">Internal</span>
                            </label>
                            <label>
                                <input
                                    type="radio"
                                    id={`storage[external]`}
                                    name={`storage`}
                                    value={DataStorageExternal}
                                    onChange={(_) =>
                                        setStorage(DataStorageExternal)
                                    }
                                    defaultChecked={
                                        storage === DataStorageExternal
                                    }
                                    className="input-basic"
                                />
                                <span className="pl-2">External</span>
                            </label>
                        </fieldset>
                    </div>
                    {storage === DataStorageInternal ? (
                        <StorageInternal dataSchemas={data_schemas} />
                    ) : (
                        <StorageExternal />
                    )}
                </div>
                <div className="px-4 flex gap-2 justify-end">
                    <button
                        type="button"
                        className="btn-cancel"
                        onMouseDown={cancel}
                    >
                        Cancel
                    </button>
                    <button
                        type="submit"
                        className="btn-submit flex gap-2 items-center"
                    >
                        <Icon.Save />
                        Save
                    </button>
                </div>
            </form>
        </div>
    );
}

interface StorageInternalProps {
    dataSchemas: DataSchema[];
}
function StorageInternal({ dataSchemas }: StorageInternalProps) {
    return (
        <div>
            <label>
                <span className="block font-semibold">Data schema</span>
                <select
                    id={`storage[schema]`}
                    name={`storage[schema]`}
                    className="input-basic"
                    defaultValue=""
                    required
                >
                    <option disabled hidden>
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
        </div>
    );
}

interface SourcesListProps {}
function StorageExternal({}: SourcesListProps) {
    const [sources, setSources] = useState<DataTypeSourceInput[]>([
        {
            id: 0,
            label: "",
            storage: DataStorageInternal,
        },
    ]);

    function add_source(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }

        const id =
            sources
                .map((source) => source.id)
                .reduce((a, b) => Math.max(a, b), -1) + 1;
        const source = {
            id,
            label: "",
            storage: DataStorageInternal,
        } satisfies DataTypeSourceInput;
        setSources([...sources, source]);
    }

    function remove_source(id: number, e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }

        setSources(sources.filter((source) => source.id !== id));
    }

    function update_label(idx: number, e: ChangeEvent<HTMLInputElement>) {
        const source = sources[idx]!;
        source.label = e.target.value;
        if (source.label.length === 0) {
            setSources([...sources]);
            return;
        }

        e.target.setCustomValidity("");
        const matching = sources.findIndex(
            (s) => s.id !== source.id && s.label === e.target.value,
        );
        if (matching > -1) {
            e.target.setCustomValidity(
                `Label must be unique. Duplicates ${matching + 1}.`,
            );
            e.target.reportValidity();
        }

        setSources([...sources]);
    }

    return (
        <fieldset className="">
            <div className="flex gap-2">
                <legend className="font-semibold font-lg">Sources</legend>
                <div>
                    <button
                        type="button"
                        className="btn-action"
                        title="Add source"
                        onMouseDown={add_source}
                    >
                        <icon.Plus />
                        Add source
                    </button>
                </div>
            </div>
            <div className="relative grid grid-cols-[repeat(7,max-content)] gap-x-4 gap-y-2 pt-2">
                <div
                    className={
                        "grid col-span-full grid-cols-subgrid \
                        py-1 font-semibold bg-gray-200 dark:bg-gray-700 \
                        rounded-t"
                    }
                >
                    <div className="col-1 text-center px-2">#</div>
                    <div className="col-2">Name</div>
                    <div className="col-3">Required</div>
                    <div className="col-4">Description</div>
                    <div className="col-5 px-2">Cardinality</div>
                    <div className="col-6">File types</div>
                    <div className="col-7"></div>
                </div>
                <ol className="contents">
                    {sources.map((source, idx) => {
                        return (
                            <li
                                key={source.id}
                                className="grid col-span-full grid-cols-subgrid group last:pb-2"
                            >
                                <div className="col-1 text-center">
                                    <span className="align-middle">
                                        {idx + 1}
                                    </span>
                                </div>
                                <label className="col-2">
                                    <span className="sr-only">Name</span>
                                    <input
                                        type="text"
                                        id={`source[${idx}][label]`}
                                        name={`source[${idx}][label]`}
                                        placeholder="Source label"
                                        className="input-basic"
                                        onChange={(e) => update_label(idx, e)}
                                        required
                                    />
                                </label>
                                <label className="col-3 text-center">
                                    <span className="sr-only">Required</span>
                                    <input
                                        type="checkbox"
                                        id={`source[${idx}][required]`}
                                        name={`source[${idx}][required]`}
                                        className="input-basic"
                                        defaultChecked={true}
                                    />
                                </label>
                                <label className="col-4">
                                    <span className="sr-only">Description</span>
                                    <textarea
                                        id={`source[${idx}][description]`}
                                        name={`source[${idx}][description]`}
                                        className="input-basic h-8"
                                        placeholder="Source description"
                                    ></textarea>
                                </label>
                                <div className="col-5 px-2">
                                    <fieldset className="flex border rounded">
                                        <legend className="sr-only">
                                            Cardinality
                                        </legend>
                                        <label
                                            className="px-2 py-1 has-checked:bg-blue-100 dark:has-checked:bg-primary-900 rounded"
                                            title="Accept a single file"
                                        >
                                            <input
                                                type="radio"
                                                id={`source[${idx}][cardinality][single]`}
                                                name={`source[${idx}][cardinality]`}
                                                value={
                                                    DataSourceCardinalitySingle
                                                }
                                                defaultChecked={true}
                                            />
                                            <span className="pl-2 inline-flex gap-2 items-center">
                                                Single
                                                <Icon.File />
                                            </span>
                                        </label>
                                        <label
                                            className="px-2 py-1 has-checked:bg-blue-100 dark:has-checked:bg-primary-900 rounded"
                                            title="Accept multiple files"
                                        >
                                            <input
                                                type="radio"
                                                id={`source[${idx}][cardinality][multiple]`}
                                                name={`source[${idx}][cardinality]`}
                                                value={
                                                    DataSourceCardinalityMultiple
                                                }
                                            />
                                            <span className="pl-2 inline-flex gap-2 items-center">
                                                Multiple
                                                <Icon.Files />
                                            </span>
                                        </label>
                                    </fieldset>
                                </div>
                                <label
                                    className="col-6"
                                    title="Comma separated list of accepted media types (e.g. .jpg, .pdf, text/csv)"
                                >
                                    <span className="sr-only">Media types</span>
                                    <input
                                        type="text"
                                        id={`source[${idx}][media_types]`}
                                        name={`source[${idx}][media_types]`}
                                        className="input-basic"
                                        placeholder="Media types"
                                    />
                                </label>
                                <div className="col-7">
                                    <button
                                        type="button"
                                        className="btn-cmd invisible group-hover:visible"
                                        onMouseDown={(e) =>
                                            remove_source(source.id, e)
                                        }
                                    >
                                        <icon.Trash />
                                    </button>
                                </div>
                            </li>
                        );
                    })}
                </ol>
                <div
                    aria-hidden="true"
                    className="absolute inset-0 col-start-5 col-end-6 border border-gray-500 rounded pointer-events-none"
                    style={{ gridRow: `1 / span ${sources.length + 1}` }}
                ></div>
            </div>
        </fieldset>
    );
}
