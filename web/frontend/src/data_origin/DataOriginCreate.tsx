import {
    MouseButton,
    QUERY_KEY_DATA_ORIGINS,
    QUERY_KEY_DATA_TYPES,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import { FormInputError } from "@/components/Error";
import Icon from "@/icon";
import dataService from "@/service/data.service";
import { useSuspenseQuery } from "@tanstack/react-query";
import { useForm } from "@tanstack/react-form";
import { Suspense, type MouseEvent, type SubmitEvent } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { useNavigate } from "react-router";
import type { UUIDTypes } from "uuid";
import { toast } from "sonner";

export default function () {
    const navigate = useNavigate();

    function close(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    return (
        <div>
            <div className="px-4 pt-2 flex justify-between">
                <div>
                    <h1 className="title">New data origin</h1>
                </div>
                <div>
                    <button
                        type="button"
                        className="btn-cmd"
                        onMouseDown={close}
                    >
                        <Icon.Close />
                    </button>
                </div>
            </div>
            <div className="px-4 pt-2">
                <ErrorBoundary FallbackComponent={DataOriginError}>
                    <Suspense fallback={<Loading />}>
                        <DataOrigin />
                    </Suspense>
                </ErrorBoundary>
            </div>
        </div>
    );
}

function DataOriginError({ resetErrorBoundary, error }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data origins"}
        />
    );
}

type FormDataOriginCreateValue = {
    label: string;
    description: string;
    dataTypes: UUIDTypes[];
};

function useFormDataOriginCreate() {
    const navigate = useNavigate();

    return useForm({
        defaultValues: {
            label: "",
            description: "",
            dataTypes: [],
        } as FormDataOriginCreateValue,
        onSubmit: async ({ value, createErrorMap }) =>
            dataService
                .dataOriginCreate({
                    label: value.label.trim(),
                    description: value.description.trim(),
                    active: true,
                    dataTypes: value.dataTypes,
                })
                .then((_id) => {
                    toast.success("Origin created");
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
                }),
    });
}

function DataOrigin() {
    const { data: origins } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_ORIGINS],
        queryFn: dataService.dataOrigins,
    });
    const { data: dataTypes } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });
    const labels = origins.map((origin) => origin.Label);

    const form = useFormDataOriginCreate();

    async function onSubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    return (
        <form onSubmit={onSubmit} className="flex flex-col gap-2">
            <div className="flex flex-col gap-2">
                <form.Field
                    name="label"
                    validators={[
                        {
                            triggers: ["change"],
                            run: ({ value }) =>
                                labels.includes(value.trim())
                                    ? "Label already exists"
                                    : undefined,
                        },
                    ]}
                >
                    {(field) => (
                        <div>
                            <label>
                                <span className="sr-only">Label</span>
                                <input
                                    type="text"
                                    id="label"
                                    name={field.name}
                                    className="input-basic"
                                    placeholder="Label"
                                    minLength={1}
                                    value={field.value}
                                    onChange={(e) =>
                                        field.handleChange(e.target.value)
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
                            <span className="sr-only">Description</span>
                            <textarea
                                id="description"
                                name={field.name}
                                className="input-basic"
                                placeholder="Description"
                                rows={5}
                                cols={40}
                                value={field.value}
                                onChange={(e) =>
                                    field.handleChange(e.target.value)
                                }
                            />
                        </label>
                    )}
                </form.Field>
                <form.ArrayField name="dataTypes">
                    {(field) => (
                        <fieldset className="flex gap-4">
                            <legend>
                                Data types possible from this origin
                            </legend>
                            {dataTypes.map((dtype) => (
                                <label
                                    title={dtype.Description}
                                    key={uuidToString(dtype.Id)}
                                >
                                    <input
                                        type="checkbox"
                                        value={dtype.Id}
                                        className="input-basic"
                                        checked={field.value.includes(dtype.Id)}
                                        onChange={(e) => {
                                            if (e.target.checked) {
                                                field.pushValue(dtype.Id);
                                            } else {
                                                const idx =
                                                    field.value.findIndex(
                                                        (id) => id === dtype.Id,
                                                    );
                                                field.removeValue(idx);
                                            }
                                        }}
                                    />
                                    <span className="pl-1">{dtype.Label}</span>
                                </label>
                            ))}
                        </fieldset>
                    )}
                </form.ArrayField>
            </div>
            <div>
                <form.Subscribe
                    selector={(state) => [state.isSubmitting, state.canSubmit]}
                >
                    {([isSubmitting, canSubmit]) => (
                        <button
                            type="submit"
                            className="btn-submit"
                            disabled={!canSubmit}
                        >
                            {isSubmitting ? "Saving" : "Create"}
                        </button>
                    )}
                </form.Subscribe>
            </div>
            <form.Subscribe selector={(state) => state.errors}>
                {(errors) => <FormInputError errors={errors} />}
            </form.Subscribe>
        </form>
    );
}
