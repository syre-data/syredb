import { Loading, StandardError } from "@/components";
import { useQueryClient, useSuspenseQuery } from "@tanstack/react-query";
import {
    Suspense,
    useContext,
    useState,
    type MouseEvent,
    type SubmitEvent,
} from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { Navigate, useNavigate, useParams } from "react-router";
import * as uuid from "uuid";
import icon from "@/icon";
import * as common from "@/common";
import app_service from "@/service/app.service";
import user_service from "@/service/user.service";
import isEmail from "validator/lib/isEmail";
import { StatusCodes } from "http-status-codes";
import { Context } from "@/AppStateContext";
import {
    APP_ERR_EMAIL_NOT_SENT,
    DbPermissionOwner,
    DbPermissionUserModify,
    type AccountStatus,
    type DbPermission,
    type User,
} from "@/types";
import { toast } from "sonner";
import { AppError } from "@/errors";
import { useForm } from "@tanstack/react-form";
import { FormInputError } from "@/components/Error";
import DbPermissionsFieldset from "./DbPermissionsFieldset";
import { AccountStatusFormToggle } from "./AccountStatus";

export default function () {
    const { user_id: user_id_value } = useParams();
    if (!user_id_value) {
        return <Navigate to="/" replace />;
    }
    const user_id = uuid.parse(user_id_value);

    const ctx = useContext(Context);
    const user = ctx.user;
    const canModifyUsers = common.hasDbPermission(
        DbPermissionUserModify,
        user.DbPermissions,
    );
    if (!canModifyUsers) {
        console.debug("insufficient permissions to edit user");
        return <Navigate to="/" replace />;
    }

    return (
        <main>
            <h1 className="title text-xl font-bold px-4 py-2">Edit user</h1>
            <ErrorBoundary FallbackComponent={UserEditError}>
                <Suspense fallback={<Loading />}>
                    <UserEdit user_id={user_id} />
                </Suspense>
            </ErrorBoundary>
        </main>
    );
}

function UserEditError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load user"}
        />
    );
}
interface UserEditFormValues {
    email: string;
    name: string;
    accountStatus: AccountStatus;
    dbPermissions: DbPermission[];
}

function useFormUserEdit(user: User, defaultValues: UserEditFormValues) {
    const navigate = useNavigate();
    const queryClient = useQueryClient();

    return useForm({
        defaultValues,
        onSubmit: async ({ value, createErrorMap }) => {
            if (!isEmail(value.email)) {
                return createErrorMap({
                    fields: {
                        email: "Invalid email",
                    },
                });
            }

            let dbPermissions = value.dbPermissions;
            if (value.dbPermissions.includes(DbPermissionOwner)) {
                dbPermissions = [DbPermissionOwner];
            }

            const update = {
                Id: user.Id,
                AccountStatus: value.accountStatus,
                Email: value.email,
                Name: value.name,
                DbPermissions: dbPermissions,
            };

            return user_service
                .userUpdate(update)
                .then((_) => {
                    queryClient.invalidateQueries({
                        queryKey: [
                            common.QUERY_KEY_USER,
                            common.uuidToString(user.Id),
                        ],
                    });
                    toast.success("User updated");
                    navigate(-1);
                })
                .catch((err) => {
                    if (
                        err instanceof AppError &&
                        err.status === StatusCodes.CONFLICT
                    ) {
                        return createErrorMap({
                            fields: {
                                email: "Email already exists",
                            },
                            form: "User already exists.",
                        });
                    }

                    return createErrorMap({
                        form: err instanceof Error ? err.message : String(err),
                    });
                });
        },
    });
}

interface UserEditProps {
    user_id: uuid.UUIDTypes;
}
function UserEdit({ user_id }: UserEditProps) {
    const { data: user } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_USER, common.uuidToString(user_id)],
        queryFn: async () => user_service.user(user_id),
    });
    const { data: dbPermissions } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DB_PERMISSIONS],
        queryFn: app_service.dbPermissions,
    });
    const navigate = useNavigate();

    const defaultValues: UserEditFormValues = {
        email: user.Email,
        name: user.Name,
        accountStatus: user.AccountStatus,
        dbPermissions: user.DbPermissions,
    };
    const form = useFormUserEdit(user, defaultValues);

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button != common.MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    async function update_user(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    const canAssignDbOwner =
        dbPermissions.find(
            (permission) => permission.Id === DbPermissionOwner,
        ) !== undefined;
    return (
        <div>
            <form.Subscribe selector={(state) => state.errors}>
                {(errors) => (
                    <FormInputError
                        errors={errors}
                        className="bg-red-700 rounded-lg px-4 py-2 text-white"
                    />
                )}
            </form.Subscribe>
            <form onSubmit={update_user} className="py-2">
                <div className="flex flex-col gap-2">
                    <section>
                        <div className="px-4">
                            <h2 className="text-lg font-semibold">
                                User details
                            </h2>
                            <div className="flex gap-4">
                                <form.Field
                                    name="email"
                                    validators={[
                                        {
                                            triggers: ["change"],
                                            run: ({ value }) =>
                                                value !== "" && !isEmail(value)
                                                    ? "Invalid email"
                                                    : undefined,
                                        },
                                    ]}
                                >
                                    {(field) => (
                                        <div>
                                            <label>
                                                <span className="block font-semibold pb-1">
                                                    Email
                                                </span>
                                                <input
                                                    type="text"
                                                    id="email"
                                                    name={field.name}
                                                    placeholder="Email"
                                                    className="input-basic"
                                                    value={field.value}
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target.value,
                                                        )
                                                    }
                                                    onBlur={field.handleBlur}
                                                    aria-invalid={
                                                        !field.meta.isValid
                                                    }
                                                    required
                                                />
                                            </label>
                                            <FormInputError
                                                errors={field.meta.errors}
                                            />
                                        </div>
                                    )}
                                </form.Field>
                                <form.Field name="name">
                                    {(field) => (
                                        <label>
                                            <span className="block font-semibold pb-1">
                                                Name
                                            </span>
                                            <input
                                                type="text"
                                                id="name"
                                                name={field.name}
                                                placeholder="Name"
                                                className="input-basic"
                                                value={field.value}
                                                onChange={(e) =>
                                                    field.handleChange(
                                                        e.target.value,
                                                    )
                                                }
                                                onBlur={field.handleBlur}
                                                required
                                            />
                                        </label>
                                    )}
                                </form.Field>
                            </div>
                            <div className="pt-4">
                                <form.Field name="accountStatus">
                                    {(field) => {
                                        return (
                                            <AccountStatusFormToggle
                                                field={field}
                                            />
                                        );
                                    }}
                                </form.Field>
                            </div>
                        </div>
                    </section>
                    <section className="p-4">
                        <form.Field name="dbPermissions">
                            {(field) => (
                                <DbPermissionsFieldset
                                    field={field}
                                    dbPermissions={dbPermissions}
                                    canAssignDbOwner={canAssignDbOwner}
                                    className="border border-gray-400 dark:border-gray-700 rounded overflow-hidden"
                                />
                            )}
                        </form.Field>
                    </section>
                </div>
                <div className="flex gap-2 pt-4 px-4">
                    <div className="grow flex gap-2">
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
                                        {isSubmitting ? (
                                            <>
                                                <span className="pr-2 inline-block">
                                                    <icon.Spinner className="animate-spin" />
                                                </span>
                                                Updating user
                                            </>
                                        ) : (
                                            <>Update user</>
                                        )}
                                    </button>
                                )}
                            </form.Subscribe>
                        </div>
                        <div>
                            <button
                                type="button"
                                onMouseDown={cancel}
                                className="btn-cancel"
                            >
                                Cancel
                            </button>
                        </div>
                    </div>
                    <div className="py-2">
                        <PasswordReset user={user} />
                    </div>
                </div>
            </form>
        </div>
    );
}

interface PasswordResetProps {
    user: User;
}
function PasswordReset({ user }: PasswordResetProps) {
    const [pending, setPending] = useState(false);

    async function confirm_reset(e: MouseEvent) {
        if (e.button !== common.MouseButton.Primary) {
            return;
        }
        setPending(true);

        const confirm = window.confirm(
            `Reset ${user.Name}'s <${user.Email}> password?`,
        );
        if (!confirm) {
            setPending(false);
            return;
        }

        await user_service
            .passwordReset(user.Id)
            .catch((err: AppError) => {
                if (err.cause === APP_ERR_EMAIL_NOT_SENT) {
                    toast.error(
                        `Could not send user email. Alert them their new password is ${err.payload}`,
                    );
                } else {
                    console.debug(err);
                    toast.error("Could not reset password");
                }
            })
            .finally(() => {
                setPending(false);
            });
    }

    return (
        <div className="px-4">
            <button
                id="password-reset"
                type="button"
                className="btn-danger"
                onMouseDown={confirm_reset}
                disabled={pending}
            >
                Reset password
            </button>
        </div>
    );
}
