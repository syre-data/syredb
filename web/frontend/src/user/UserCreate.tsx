import { Suspense, useContext, useEffect, useRef, useState } from "react";
import type { MouseEvent, ComponentProps, SubmitEvent } from "react";
import { useNavigate } from "react-router";
import { MouseButton } from "../common";
import { StatusCodes } from "http-status-codes";
import * as common from "@/common";
import user_service from "@/service/user.service";
import app_service from "@/service/app.service";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";
import { useSuspenseQuery } from "@tanstack/react-query";
import { StandardError } from "@/components";
import { Loading } from "@/components";
import {
    APP_ERR_EMAIL_NOT_SENT,
    DbPermissionOwner,
    type DbPermission,
} from "@/types";
import { Toaster, toast } from "sonner";
import type { AppError } from "@/errors";
import { useForm } from "@tanstack/react-form";
import Icon from "../icon";
import { Context } from "@/AppStateContext";
import { FormInputError } from "@/components/Error";
import classNames from "classnames";
import DbPermissionsFieldset from "./DbPermissionsFieldset";

export default function () {
    return (
        <main>
            <h1 className="px-4 pt-2 text-xl font-bold">New user</h1>
            <ErrorBoundary FallbackComponent={LoadError}>
                <Suspense fallback={<Loading />}>
                    <UserCreate className="p-4" />
                </Suspense>
            </ErrorBoundary>
        </main>
    );
}

function LoadError({ resetErrorBoundary, error }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not load database permissions"}
        />
    );
}

type UserCreateFormValues = {
    email: string;
    name: string;
    dbPermissions: DbPermission[];
};

function useFormUserCreate(onEmailNotSent: (password: string) => void) {
    const navigate = useNavigate();
    const form = useForm({
        defaultValues: {
            email: "",
            name: "",
            dbPermissions: [],
        } as UserCreateFormValues,
        onSubmit: async ({ value, createErrorMap }) => {
            let dbPermissions = value.dbPermissions;
            if (value.dbPermissions.includes(DbPermissionOwner)) {
                dbPermissions = [DbPermissionOwner];
            }

            const user = {
                email: value.email.trim(),
                name: value.name.trim(),
                password: "",
                dbPermissions: dbPermissions,
            };
            return user_service
                .userCreate(user)
                .then(async (_) => {
                    toast.success("User created");
                    return navigate(-1);
                })
                .catch(async (err: AppError) => {
                    if (err.status == StatusCodes.CONFLICT) {
                        return createErrorMap({
                            fields: {
                                email: "A user with this email already exists",
                            },
                        });
                    }

                    if (err.cause === APP_ERR_EMAIL_NOT_SENT) {
                        onEmailNotSent(err.payload);
                        return;
                    }

                    return createErrorMap({
                        form: err.message,
                    });
                });
        },
    });

    return form;
}

function UserCreate(props: ComponentProps<"form">) {
    const ctx = useContext(Context);
    const navigate = useNavigate();
    const [password, setPassword] = useState("");
    const errorPasswordDialog = useRef<HTMLDialogElement>(null);
    const { data: dbPermissions } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_DB_PERMISSIONS],
        queryFn: app_service.dbPermissions,
    });

    useEffect(() => {
        const dialog = errorPasswordDialog.current;
        if (dialog === null) {
            return;
        }

        if (password !== "" && !dialog.open) {
            dialog.showModal();
        } else if (password === "" && dialog.open) {
            dialog.close();
        }
    }, [password]);

    function cancel(e: MouseEvent<HTMLButtonElement>) {
        if (e.button != MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    async function copyEmail(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        try {
            await navigator.clipboard.writeText(
                form.getFieldValue("email").trim(),
            );
            toast.success("Email copied", {
                toasterId: "password-dialog",
            });
        } catch (error) {
            toast.error("Could not copy email", {
                description:
                    error instanceof Error ? error.message : String(error),
                toasterId: "password-dialog",
            });
        }
    }

    async function copyPassword(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        try {
            await navigator.clipboard.writeText(password);
            toast.success("Password copied", {
                toasterId: "password-dialog",
            });
        } catch (error) {
            toast.error("Could not copy password", {
                description:
                    error instanceof Error ? error.message : String(error),
                toasterId: "password-dialog",
            });
        }
    }

    const form = useFormUserCreate(setPassword);
    async function onsubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        await form.handleSubmit();
    }

    function sendPasswordHref(email: string, password: string): string {
        const subj = "SyreDB login";
        const body = `Hi ${form.getFieldValue("name")},
        
Your SyreDB account has been created. You can login with this email using the password:
${password}
Be sure to change your password when you first log in.`;

        return `mailto:${encodeURIComponent(email)}?subject=${encodeURIComponent(subj)}&body=${encodeURIComponent(body)}`;
    }

    const canAssignDbOwner = common.hasDbPermission(
        DbPermissionOwner,
        ctx.user.DbPermissions,
    );

    return (
        <>
            <form {...props} onSubmit={onsubmit}>
                <div className="flex flex-col gap-2">
                    <section>
                        <h2 className="text-lg font-semibold">User details</h2>
                        <div className="flex gap-4">
                            <form.Field name="email">
                                {(field) => {
                                    return (
                                        <div>
                                            <label>
                                                <span className="block font-semibold pb-1">
                                                    Email
                                                </span>
                                                <input
                                                    id="email"
                                                    name="email"
                                                    type="text"
                                                    placeholder="Email"
                                                    value={field.value}
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target.value.trimStart(),
                                                        )
                                                    }
                                                    className="input-basic"
                                                    autoComplete="email"
                                                    aria-invalid={
                                                        field.errors.length > 0
                                                    }
                                                    required
                                                />
                                            </label>
                                            <FormInputError
                                                errors={field.errors}
                                            />
                                        </div>
                                    );
                                }}
                            </form.Field>
                            <form.Field name="name">
                                {(field) => {
                                    return (
                                        <div>
                                            <label>
                                                <span className="block font-semibold pb-1">
                                                    Name
                                                </span>
                                                <input
                                                    id="name"
                                                    name="name"
                                                    type="text"
                                                    placeholder="Name"
                                                    value={field.value}
                                                    onChange={(e) =>
                                                        field.handleChange(
                                                            e.target.value.trimStart(),
                                                        )
                                                    }
                                                    className="input-basic"
                                                    autoComplete="name"
                                                    required
                                                />
                                            </label>
                                        </div>
                                    );
                                }}
                            </form.Field>
                        </div>
                    </section>
                    <section className="pt-4">
                        <form.Field name="dbPermissions">
                            {(field) => {
                                return (
                                    <DbPermissionsFieldset
                                        field={field}
                                        dbPermissions={dbPermissions}
                                        canAssignDbOwner={canAssignDbOwner}
                                        className="border border-gray-400 dark:border-gray-700 rounded overflow-hidden"
                                    />
                                );
                            }}
                        </form.Field>
                    </section>
                    <div className="flex gap-2 pt-4">
                        <form.Subscribe
                            selector={(state) =>
                                [state.canSubmit, state.isSubmitting] as const
                            }
                        >
                            {([canSubmit, isSubmitting]) => {
                                return (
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
                                            className="btn-submit text-center grid"
                                            disabled={
                                                !canSubmit || isSubmitting
                                            }
                                        >
                                            <span
                                                aria-hidden={!isSubmitting}
                                                className={classNames({
                                                    "col-1 row-1": true,
                                                    invisible: isSubmitting,
                                                })}
                                            >
                                                Create user
                                            </span>
                                            <span
                                                aria-hidden={isSubmitting}
                                                className={classNames({
                                                    "col-1 row-1": true,
                                                    invisible: !isSubmitting,
                                                })}
                                            >
                                                Creating user
                                            </span>
                                        </button>
                                    </>
                                );
                            }}
                        </form.Subscribe>
                    </div>
                </div>
            </form>
            <dialog
                ref={errorPasswordDialog}
                id="dlg-err-password"
                className={
                    "backdrop:backdrop-blur-sm backdrop:bg-black/30 dark:bg-gray-800 \
                    dark:text-white px-8 py-4 rounded m-auto"
                }
                onClose={() => setPassword("")}
            >
                <Toaster id="password-dialog" position="top-center" />
                <div className="flex flex-col gap-4">
                    <div className="flex flex-col gap-4">
                        <div className="text-center text-2xl">
                            <div className="inline-block aspect-square bg-red-700 rounded-lg p-1">
                                <Icon.MailX />
                            </div>
                            <h1 className="font-bold">Password not sent!</h1>
                        </div>
                        <p>
                            We couldn’t email the user their password. Copy it
                            below and send it to them securely. They should
                            change it after signing in.
                        </p>
                        <div className="flex flex-col m-auto gap-2 max-w-200">
                            <div className="relative flex gap-2 items-center py-2 bg-gray-200 dark:bg-gray-700 rounded">
                                <span className="px-4 border-r border-gray-300 dark:border-gray-500">
                                    <Icon.Mail />
                                </span>
                                <span className="font-bold select-all">
                                    {form.getFieldValue("email").trim()}
                                </span>
                                <button
                                    type="button"
                                    className={
                                        "absolute right-4 top-1/2 -translate-y-1/2 cursor-pointer \
                                    text-sm p-1 aspect-square bg-gray-300 dark:bg-gray-600 rounded-sm"
                                    }
                                    title="Copy email"
                                    onMouseDown={copyEmail}
                                >
                                    <Icon.Copy />
                                </button>
                            </div>
                            <div className="relative flex gap-2 items-center py-2 bg-gray-200 dark:bg-gray-700 rounded">
                                <span className="px-4 border-r border-gray-300 dark:border-gray-500">
                                    <Icon.Key />
                                </span>
                                <span className="font-bold select-all">
                                    {password}
                                </span>
                                <button
                                    type="button"
                                    className={
                                        "absolute right-4 top-1/2 -translate-y-1/2 cursor-pointer \
                                    text-sm p-1 aspect-square bg-gray-300 dark:bg-gray-600 rounded-sm"
                                    }
                                    title="Copy password"
                                    onMouseDown={copyPassword}
                                >
                                    <Icon.Copy />
                                </button>
                            </div>
                        </div>
                    </div>
                    <div className="flex gap-8 justify-center">
                        <button
                            type="button"
                            command="close"
                            commandfor="dlg-err-password"
                            className={
                                "flex gap-2 items-center px-4 py-2 \
                                bg-blue-600 text-white text-md font-semibold rounded cursor-pointer"
                            }
                            onClick={cancel}
                        >
                            <Icon.Check className="inline-block" /> I have sent
                            the user their password
                        </button>
                        <a
                            href={sendPasswordHref(
                                form.getFieldValue("email").trim(),
                                password,
                            )}
                            target="_blank"
                            className={
                                "px-4 py-2 bg-gray-200 dark:bg-gray-600 \
                                border rounded flex gap-2 items-center font-semibold"
                            }
                        >
                            <Icon.Mail className="inline-block" />
                            Open mail
                        </a>
                    </div>
                </div>
            </dialog>
        </>
    );
}
