import {
    MouseButton,
    QUERY_KEY_DATA_ORIGIN,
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
import { Navigate, useNavigate, useParams } from "react-router";
import { toast } from "sonner";
import { parse, type UUIDTypes } from "uuid";
import ActiveFormToggle from "@/components/Active";

export default function () {
    const { data_origin_id: origin_id_value } = useParams();
    if (!origin_id_value) {
        return <Navigate to="/" replace />;
    }
    const originId = parse(origin_id_value);

    return (
        <ErrorBoundary FallbackComponent={DataOriginError}>
            <Suspense fallback={<Loading />}>
                <DataOrigin originId={originId} />
            </Suspense>
        </ErrorBoundary>
    );
}

function DataOriginError({ resetErrorBoundary, error }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load data origin"}
        />
    );
}

function useFormDataOriginEdit(
    id: UUIDTypes,
    label: string,
    description: string,
    active: boolean,
    dataTypes: UUIDTypes[],
) {
    const navigate = useNavigate();
    return useForm({
        defaultValues: {
            label,
            description,
            active,
            dataTypes,
        },
        onSubmit: async ({ value, createErrorMap }) => {
            try {
                await dataService.dataOriginUpdate({
                    Id: uuidToString(id),
                    Label: value.label.trim(),
                    Description: value.description.trim(),
                    Active: value.active,
                    DataTypes: value.dataTypes,
                });
                toast.success("Origin updated");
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

interface DataOriginProps {
    originId: UUIDTypes;
}
function DataOrigin({ originId }: DataOriginProps) {
    const { data: origin } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_ORIGIN, originId],
        queryFn: async () => dataService.dataOriginById(originId),
    });
    const { data: dataTypes } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPES],
        queryFn: dataService.dataTypesGetAll,
    });
    const navigate = useNavigate();
    const form = useFormDataOriginEdit(
        origin.Id,
        origin.Label,
        origin.Description,
        origin.Active,
        origin.DataTypes,
    );

    function close(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    async function onSubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    return (
        <div>
            <div className="px-4 pt-2 flex justify-between">
                <div>
                    <h1 className="title">Data origin</h1>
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
                <form onSubmit={onSubmit}>
                    <div className="flex flex-col gap-2">
                        <div className="flex flex-col gap-2">
                            <form.Field name="active">
                                {(field) => (
                                    <label>
                                        <ActiveFormToggle
                                            value={field.value}
                                            onChange={(active) =>
                                                field.handleChange(active)
                                            }
                                        />
                                    </label>
                                )}
                            </form.Field>
                            <form.Field name="label">
                                {(field) => (
                                    <div>
                                        <label>
                                            <span className="sr-only">
                                                Label
                                            </span>
                                            <input
                                                type="text"
                                                id="label"
                                                name={field.name}
                                                className="input-basic w-72"
                                                value={field.value}
                                                placeholder="Label"
                                                minLength={1}
                                                onChange={(e) =>
                                                    field.handleChange(
                                                        e.target.value,
                                                    )
                                                }
                                                onBlur={field.handleBlur}
                                                aria-invalid={
                                                    field.errors.length > 0
                                                }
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
                                        <span className="sr-only">
                                            Description
                                        </span>
                                        <textarea
                                            id="description"
                                            name={field.name}
                                            className="input-basic w-96"
                                            value={field.value}
                                            placeholder="Description"
                                            rows={5}
                                            onChange={(e) =>
                                                field.handleChange(
                                                    e.target.value,
                                                )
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
                                                    checked={field.value.includes(
                                                        dtype.Id,
                                                    )}
                                                    onChange={(e) => {
                                                        if (e.target.checked) {
                                                            field.pushValue(
                                                                dtype.Id,
                                                            );
                                                        } else {
                                                            const idx =
                                                                field.value.findIndex(
                                                                    (id) =>
                                                                        id ===
                                                                        dtype.Id,
                                                                );
                                                            field.removeValue(
                                                                idx,
                                                            );
                                                        }
                                                    }}
                                                />
                                                <span className="pl-1">
                                                    {dtype.Label}
                                                </span>
                                            </label>
                                        ))}
                                    </fieldset>
                                )}
                            </form.ArrayField>
                        </div>
                        <div>
                            <form.Subscribe
                                selector={(state) => state.isSubmitting}
                            >
                                {(isSubmitting) => (
                                    <button
                                        type="submit"
                                        className="btn-submit"
                                        disabled={isSubmitting}
                                    >
                                        Update
                                    </button>
                                )}
                            </form.Subscribe>
                        </div>
                        <form.Subscribe selector={(state) => state.errors}>
                            {(errors) => <FormInputError errors={errors} />}
                        </form.Subscribe>
                    </div>
                </form>
            </div>
        </div>
    );
}
