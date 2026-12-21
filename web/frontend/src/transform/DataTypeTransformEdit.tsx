import { Context } from "@/AppStateContext";
import {
    hasDbPermission,
    MouseButton,
    QUERY_KEY_DATA_TYPE_TRANSFORM_RESOURCES,
    QUERY_KEY_DATA_TYPE_TRANSFORMS,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import ActiveFormToggle from "@/components/Active";
import Icon from "@/icon";
import transformService from "@/service/transform.service";
import {
    DataStorageFiles,
    DataStorageTable,
    DbPermissionDataTypeTransformModify,
    type DataType,
    type DataTypeFiles,
    type DataTypeTable,
    type DataTypeTransformCmdRx,
    type DataTypeTransformEditData,
    type DataTypeTransformEditForm,
    type DataTypeTransformRx,
} from "@/types";
import { useForm } from "@tanstack/react-form";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import { Suspense, useContext, type MouseEvent, type SubmitEvent } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Navigate, useNavigate, useParams } from "react-router";
import { toast } from "sonner";
import type { UUIDTypes } from "uuid";

export default function () {
    const { transform_id } = useParams();
    const ctx = useContext(Context);
    const user = ctx.user;
    if (!transform_id) {
        return <Navigate to={"/data-type-transforms"} />;
    }
    if (
        !hasDbPermission(
            DbPermissionDataTypeTransformModify,
            user.DbPermissions,
        )
    ) {
        toast.warning("You don't have permission to view that page");
        return <Navigate to={"/data-type-transforms"} />;
    }

    return (
        <ErrorBoundary FallbackComponent={TransformError}>
            <Suspense fallback={<Loading />}>
                <TransformEdit id={transform_id} />
            </Suspense>
        </ErrorBoundary>
    );
}

function TransformError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            title="Could not get transform"
            error={error as Error}
            resetErrorBoundary={resetErrorBoundary}
        />
    );
}

function useFormTransformEdit(
    transform: DataTypeTransformRx,
    cmd: DataTypeTransformCmdRx,
) {
    const navigate = useNavigate();
    const queryClient = useQueryClient();
    return useForm({
        defaultValues: {
            label: transform.Label,
            active: transform.Active,
            description: transform.Description,
            cmd: {
                cmd: cmd.Cmd,
                args: cmd.Args.join(" "),
                file: null as File | null,
                description: "",
            },
        },
        onSubmit: async ({ value }) => {
            const args = value.cmd.args
                .split("\w+")
                .map((arg) => arg.trim())
                .filter((arg) => arg !== "");
            const update = {
                id: transform.Id,
                active: value.active,
                label: value.label,
                description: value.description,
                cmd: {
                    cmd: value.cmd.cmd,
                    args: args,
                    description: value.cmd.description,
                },
            } as DataTypeTransformEditData;
            return await transformService
                .dataTypeTransformEdit(update, value.cmd.file)
                .then(() => {
                    queryClient.invalidateQueries({
                        queryKey: [QUERY_KEY_DATA_TYPE_TRANSFORMS],
                    });
                    queryClient.invalidateQueries({
                        queryKey: [
                            QUERY_KEY_DATA_TYPE_TRANSFORM_RESOURCES,
                            uuidToString(transform.Id),
                        ],
                    });
                    toast.success("Transform updated");
                    navigate(-1);
                })
                .catch((err) => {
                    console.error(err);
                    toast.error("Could not update transform");
                });
        },
    });
}

interface TransformEditProps {
    id: UUIDTypes;
}
function TransformEdit({ id }: TransformEditProps) {
    const navigate = useNavigate();
    const { data: resources } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPE_TRANSFORM_RESOURCES, uuidToString(id)],
        queryFn: async () =>
            await transformService.dataTypeTransformResources(id),
    });
    const transform = resources.Transform as DataTypeTransformRx;
    const dtypeSource = resources.DataTypeSource as DataType;
    const dtypeDestination = resources.DataTypeDestination as DataType;
    const cmds = resources.Cmds as DataTypeTransformCmdRx[];
    const cmd = cmds[0];
    if (cmd === undefined) {
        throw new Error("commands empty");
    }
    const form = useFormTransformEdit(transform, cmd);

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }
        navigate(-1);
    }

    function onSubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        form.handleSubmit();
    }

    let dtype: any;
    let srcLabel: string;
    let dstLabel: string;
    switch (dtypeSource.Storage) {
        case DataStorageFiles:
            dtype = dtypeSource as DataTypeFiles;
            srcLabel = dtype.Label;
            break;
        case DataStorageTable:
            dtype = dtypeSource as DataTypeTable;
            srcLabel = dtype.Label;
            break;
        default:
            throw new Error("invalid data type");
    }
    switch (dtypeDestination.Storage) {
        case DataStorageFiles:
            dtype = dtypeDestination as DataTypeFiles;
            dstLabel = dtype.Label;
            break;
        case DataStorageTable:
            dtype = dtypeDestination as DataTypeTable;
            dstLabel = dtype.Label;
            break;
        default:
            throw new Error("invalid data type");
    }

    return (
        <div>
            <h1 className="title px-4 pt-2">Edit transform</h1>
            <div className="flex gap-2 items-center px-4">
                {srcLabel}
                <Icon.ArrowRight className="inline" />
                {dstLabel}
            </div>
            <form onSubmit={onSubmit} className="pt-2">
                <div className="flex flex-col gap-4">
                    <div className="flex flex-col gap-2">
                        <form.Field name="active">
                            {(field) => {
                                return (
                                    <ActiveFormToggle
                                        value={field.value}
                                        onChange={field.handleChange}
                                        className="px-4"
                                    />
                                );
                            }}
                        </form.Field>
                        <label className="block px-4">
                            <span className="block font-semibold">Label</span>
                            <form.Field name="label">
                                {(field) => (
                                    <input
                                        type="text"
                                        className="input-basic"
                                        value={field.value}
                                        onChange={(e) =>
                                            field.handleChange(
                                                e.target.value.trimStart(),
                                            )
                                        }
                                    />
                                )}
                            </form.Field>
                        </label>
                        <label className="block px-4">
                            <span className="block font-semibold">
                                Description
                            </span>
                            <form.Field name="description">
                                {(field) => (
                                    <textarea
                                        className="input-basic"
                                        value={field.value}
                                        onChange={(e) =>
                                            field.handleChange(e.target.value)
                                        }
                                    ></textarea>
                                )}
                            </form.Field>
                        </label>
                        <div></div>
                    </div>
                    <div className="flex flex-col gap-2">
                        <h2 className="px-4 text-lg font-bold">Command</h2>
                        <label className="block px-4">
                            <span className="block font-semibold">Runner</span>
                            <form.Field name="cmd.cmd">
                                {(field) => {
                                    return (
                                        <input
                                            type="text"
                                            className="input-basic"
                                            value={field.value}
                                            onChange={(e) =>
                                                field.handleChange(
                                                    e.target.value,
                                                )
                                            }
                                        />
                                    );
                                }}
                            </form.Field>
                        </label>
                        <label className="block px-4">
                            <span className="block font-semibold">
                                Runner arguments
                            </span>
                            <form.Field name="cmd.args">
                                {(field) => {
                                    return (
                                        <input
                                            type="text"
                                            className="input-basic"
                                            value={field.value}
                                            onChange={(e) =>
                                                field.handleChange(
                                                    e.target.value.trimStart(),
                                                )
                                            }
                                        />
                                    );
                                }}
                            </form.Field>
                        </label>
                        <div className="px-4">
                            <span className="block font-semibold">Script</span>
                            <form.Field name="cmd.file">
                                {(field) => {
                                    return (
                                        <div className="flex gap-2 items-center">
                                            <span>
                                                {field.value?.name ??
                                                    cmd.Filename}
                                            </span>
                                            <label
                                                className={
                                                    "border rounded-full px-2 py-0.5 cursor-pointer \
                                                    bg-primary-700 hover:bg-primary-800 \
                                                    text-white font-semibold"
                                                }
                                            >
                                                Update
                                                <input
                                                    type="file"
                                                    accept=".py"
                                                    className="sr-only"
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target
                                                                .files?.[0] ??
                                                                null,
                                                        )
                                                    }
                                                />
                                            </label>
                                        </div>
                                    );
                                }}
                            </form.Field>
                        </div>
                        <label className="block px-4">
                            <span className="block font-semibold">Message</span>
                            <form.Field name="cmd.description">
                                {(field) => {
                                    return (
                                        <textarea
                                            className="input-basic"
                                            value={field.value}
                                            onChange={(e) =>
                                                field.handleChange(
                                                    e.target.value.trimStart(),
                                                )
                                            }
                                        ></textarea>
                                    );
                                }}
                            </form.Field>
                        </label>
                    </div>
                </div>
                <div className="flex gap-4 px-4 pt-4">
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
                        <Icon.Save className="inline" />
                        Save
                    </button>
                </div>
            </form>
        </div>
    );
}
