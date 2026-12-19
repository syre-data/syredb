import {
    MouseButton,
    QUERY_KEY_DATA_TYPE_TRANSFORMS,
    QUERY_KEY_DATA_TYPES,
} from "@/common";
import { Loading, StandardError } from "@/components";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import transformService from "@/service/transform.service";
import type { DataTypeTransformCreate } from "@/types";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import {
    Suspense,
    type ChangeEvent,
    type MouseEvent,
    type SubmitEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { useNavigate } from "react-router";
import { toast } from "sonner";

export default function () {
    return (
        <ErrorBoundary FallbackComponent={DataTypeTransformCreateError}>
            <Suspense fallback={<Loading />}>
                <DataTypeTransformCreate />
            </Suspense>
        </ErrorBoundary>
    );
}

function DataTypeTransformCreateError({
    error,
    resetErrorBoundary,
}: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data type transforms"}
        />
    );
}

function DataTypeTransformCreate() {
    const { data: data_types } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });
    const { data: transforms } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPE_TRANSFORMS],
        queryFn: transformService.dataTypeTransformsGetAll,
    });
    const queryClient = useQueryClient();
    const navigate = useNavigate();

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    function validate_label(e: ChangeEvent<HTMLInputElement>) {
        const input = e.target;
        const label = input.value;
        input.setCustomValidity("");
        if (label.length === 0) {
            input.setCustomValidity("Label is required");
        }
        if (
            transforms.findIndex((transform) => transform.Label === label) > -1
        ) {
            input.setCustomValidity("Label already exists");
        }
    }

    function validate_source_dest(e: ChangeEvent<HTMLSelectElement>) {
        e.target.setCustomValidity("");
        const srcInput = document.getElementById(
            "source",
        )! as HTMLSelectElement;
        const dstInput = document.getElementById(
            "destination",
        )! as HTMLSelectElement;
        const src = srcInput.value;
        const dst = dstInput.value;
        if (src === dst) {
            e.target.setCustomValidity(
                "Source and destination must be different",
            );
        }
    }

    function createDataTypeTransform(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();

        const data = new FormData(e.target);
        transformService
            .dataTypeTransformCreate(data)
            .then((_id) => {
                queryClient.invalidateQueries({
                    queryKey: [QUERY_KEY_DATA_TYPE_TRANSFORMS],
                });

                toast.success("Transform created");
                navigate(-1);
            })
            .catch((err) => {
                console.error(err);
                toast.error("Could not create transform");
            });
    }

    return (
        <div>
            <div className="flex gap-2 items-center px-4 pt-2 text-xl">
                <Icon.Function />
                <h1 className="title">Create data type transform</h1>
            </div>
            <div className="pt-4">
                <form
                    onSubmit={createDataTypeTransform}
                    className="flex flex-col gap-2 px-4 w-96"
                >
                    <div className="flex flex-col gap-2">
                        <div>
                            <label>
                                <span className="block font-semibold">
                                    Label
                                </span>
                                <input
                                    type="text"
                                    id="label"
                                    name="label"
                                    className="input-basic w-full"
                                    placeholder="Label"
                                    onChange={validate_label}
                                    required
                                />
                            </label>
                        </div>
                        <fieldset className="flex gap-2 items-center">
                            <legend className="font-semibold">
                                Source & Destination
                            </legend>
                            <div className="grow">
                                <label>
                                    <span className="sr-only">
                                        Source data type
                                    </span>
                                    <select
                                        id="source"
                                        name="source"
                                        className="input-basic w-full"
                                        onChange={validate_source_dest}
                                        required
                                    >
                                        <option disabled hidden selected>
                                            Source
                                        </option>
                                        {data_types.map((data_type) => (
                                            <option
                                                key={data_type.Id.toString()}
                                                value={data_type.Id.toString()}
                                                title={
                                                    data_type.Description ?? ""
                                                }
                                            >
                                                {data_type.Label}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                            </div>
                            <div>
                                <Icon.ArrowRight />
                            </div>
                            <div className="grow">
                                <label>
                                    <span className="sr-only">
                                        Destination data type
                                    </span>
                                    <select
                                        id="destination"
                                        name="destination"
                                        className="input-basic w-full"
                                        onChange={validate_source_dest}
                                        required
                                    >
                                        <option disabled hidden selected>
                                            Destination
                                        </option>
                                        {data_types.map((data_type) => (
                                            <option
                                                key={data_type.Id.toString()}
                                                value={data_type.Id.toString()}
                                                title={
                                                    data_type.Description ?? ""
                                                }
                                            >
                                                {data_type.Label}
                                            </option>
                                        ))}
                                    </select>
                                </label>
                            </div>
                        </fieldset>
                        <div>
                            <label>
                                <span className="block font-semibold">
                                    Script
                                </span>
                                <input
                                    type="file"
                                    id="script"
                                    name="script"
                                    accept=".py"
                                    className="input-basic w-full"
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
                                    placeholder="Description"
                                    className="input-basic w-full h-24"
                                ></textarea>
                            </label>
                        </div>
                    </div>
                    <div className="flex gap-2 justify-end">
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
                            Create
                        </button>
                    </div>
                </form>
            </div>
        </div>
    );
}
