import { Context } from "@/AppStateContext";
import {
    hasDbPermission,
    MouseButton,
    QUERY_KEY_DATA_TYPE_RESOURCES,
    timestampToString,
    uuidToString,
} from "@/common";
import { Loading, StandardError } from "@/components";
import UserDisplay from "@/components/UserDisplay";
import Icon from "@/icon";
import transformService from "@/service/transform.service";
import {
    DbPermissionDataTypeTransformModify,
    type DataTypeTransformCmdRx,
    type DataTypeTransformRx,
    type User,
} from "@/types";
import { useSuspenseQuery } from "@tanstack/react-query";
import {
    Suspense,
    useContext,
    type ComponentProps,
    type MouseEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Link, Navigate, useNavigate, useParams } from "react-router";
import type { UUIDTypes } from "uuid";

export default function () {
    const { transform_id } = useParams();
    if (!transform_id) {
        return <Navigate to={"/data-type-transforms"} />;
    }

    return (
        <ErrorBoundary FallbackComponent={TransformError}>
            <Suspense fallback={<Loading />}>
                <Transform id={transform_id} />
            </Suspense>
        </ErrorBoundary>
    );
}

function TransformError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            title="Could not load data type transform"
            error={error as Error}
            resetErrorBoundary={resetErrorBoundary}
        />
    );
}

interface TransformProps {
    id: UUIDTypes;
}
function Transform({ id }: TransformProps) {
    const navigate = useNavigate();
    const { data: resources } = useSuspenseQuery({
        queryKey: [QUERY_KEY_DATA_TYPE_RESOURCES, uuidToString(id)],
        queryFn: async () =>
            await transformService.dataTypeTransformResources(id),
    });
    const transform = resources.Transform as DataTypeTransformRx;
    const cmds = resources.Cmds as DataTypeTransformCmdRx[];
    const users = resources.Users as User[];
    const ctx = useContext(Context);
    const user = ctx.user;

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    const creator = users.find((user) => user.Id === transform.Creator);
    if (creator === undefined) {
        throw new Error("invalid creator");
    }

    const cmd = cmds[0];
    if (cmd === undefined) {
        throw new Error("no commands");
    }
    const cmd_creator = users.find((user) => user.Id === cmd.Creator);
    if (cmd_creator === undefined) {
        throw new Error("invalid command creator");
    }

    const canModifyTranforms = hasDbPermission(
        DbPermissionDataTypeTransformModify,
        user.DbPermissions,
    );
    const cmd_revisions = cmds.slice(1);
    return (
        <div>
            <div>
                <div className="px-4 pt-2 flex items-center justify-between group">
                    <div className="flex gap-2 items-center">
                        <h1 className="title">{transform.Label}</h1>
                        {canModifyTranforms && (
                            <div className="invisible group-hover:visible">
                                <Link to="edit" className="btn-cmd inline">
                                    <Icon.Pen className="inline align-middle" />
                                </Link>
                            </div>
                        )}
                    </div>
                    <div>
                        <button
                            type="button"
                            className="btn-cmd"
                            onMouseDown={cancel}
                        >
                            <Icon.Close />
                        </button>
                    </div>
                </div>
                <div className="px-4 text-sm text-secondary">
                    {transform.Description}
                </div>
                <div className="px-4">
                    <span>Created by</span>{" "}
                    <UserDisplay
                        userId={creator.Id}
                        email={creator.Email}
                        name={creator.Name}
                        className="inline-block"
                    />
                </div>
            </div>
            <TransformCmd cmd={cmd} user={cmd_creator} className="pt-4" />
            {cmd_revisions.length > 0 && (
                <div>
                    <h2 className="px-4">Command revisions</h2>
                    <table className="border-separate border-spacing-x-4">
                        <tbody>
                            {cmd_revisions.map((cmd) => (
                                <TransformCmdHistoryItem
                                    key={cmd.Revision}
                                    cmd={cmd}
                                    users={resources.Users}
                                />
                            ))}
                        </tbody>
                    </table>
                </div>
            )}
        </div>
    );
}

interface TransformCmdProps extends ComponentProps<"div"> {
    cmd: DataTypeTransformCmdRx;
    user: User;
}
function TransformCmd({ cmd, user, className, ...props }: TransformCmdProps) {
    const params = new URLSearchParams();
    params.set("id", uuidToString(cmd.Id));
    const downloadUrl = `/resource/data-type-transform/script?${params}`;
    return (
        <div className={`group ${className ?? ""}`} {...props}>
            <div className="flex gap-2">
                <div className="flex gap-2 items-center">
                    <h2 className="px-4 text-lg">Command</h2>
                    <div className="invisible group-hover:visible">
                        <a
                            href={downloadUrl}
                            title="Download script"
                            target="_blank"
                            download={cmd.Filename}
                        >
                            <Icon.Download />
                        </a>
                    </div>
                </div>
            </div>
            <div className="grid grid-cols-[auto_1fr] gap-x-4 gap-y-0.5 px-4">
                <div className="contents">
                    <span className="col-1 font-semibold">Created by </span>
                    <UserDisplay
                        userId={user.Id}
                        email={user.Email}
                        name={user.Name}
                        className="col-2"
                    />
                </div>
                <div className="contents">
                    <span className="col-1 font-semibold">Command</span>
                    <span className="col-2">{cmd.Cmd}</span>
                </div>
                <div className="contents">
                    <span className="col-1 font-semibold">Script</span>
                    <span className="col-2">{cmd.Filename}</span>
                </div>
                <div className="contents">
                    <span className="col-1 font-semibold">Args</span>
                    {cmd.Args.length === 0 ? (
                        <span className="col-2 text-secondary">(no args)</span>
                    ) : (
                        <span className="col-2">[{cmd.Args.join(", ")}]</span>
                    )}
                </div>
                {cmd.Description ? (
                    <div className="contents">
                        <span className="col-1 font-semibold">Message</span>
                        <span className="col-2">{cmd.Description}</span>
                    </div>
                ) : null}
            </div>
        </div>
    );
}

interface TransformCmdHistoryItemProps {
    cmd: DataTypeTransformCmdRx;
    users: User[];
}
function TransformCmdHistoryItem({ cmd, users }: TransformCmdHistoryItemProps) {
    let timestamp;
    if (cmd.Revision === 0) {
        timestamp = <span className="text-secondary">initial</span>;
    } else {
        const datetime = new Date(cmd.Revision);
        timestamp = timestampToString(datetime);
    }

    const creator = users.find((user) => user.Id === cmd.Creator);
    if (creator === undefined) {
        throw new Error("invalid creator");
    }

    return (
        <tr className="px-4">
            <td>{timestamp}</td>
            <td>
                <UserDisplay
                    userId={creator.Id}
                    email={creator.Email}
                    name={creator.Name}
                    className="inline-block"
                />
            </td>
            <td>
                {cmd.Description ?? (
                    <span className="text-secondary">(no message)</span>
                )}
            </td>
        </tr>
    );
}
