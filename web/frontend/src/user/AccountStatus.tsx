import {
    AccountStatusActive,
    AccountStatusDeactivated,
    type AccountStatus,
} from "@/types";
import type { FieldWithValue } from "@tanstack/react-form";
import classNames from "classnames";
import type { ComponentProps } from "react";

interface AccountStatusFormToggleProps extends ComponentProps<"fieldset"> {
    field: FieldWithValue<AccountStatus>;
}
export function AccountStatusFormToggle({
    field,
    className,
    ...props
}: AccountStatusFormToggleProps) {
    return (
        <fieldset
            className={`flex items-center gap-2 ${className ?? ""}`}
            {...props}
        >
            <label className="inline-flex cursor-pointer items-center">
                <input
                    type="checkbox"
                    name={field.name}
                    role="switch"
                    aria-label="Account active"
                    aria-checked={field.value === AccountStatusActive}
                    checked={field.value === AccountStatusActive}
                    className="peer sr-only"
                    onChange={(e) =>
                        field.handleChange(
                            e.target.checked
                                ? AccountStatusActive
                                : AccountStatusDeactivated,
                        )
                    }
                />
                <span
                    aria-hidden="true"
                    className={
                        "relative h-6 w-11 rounded-full bg-gray-300 \
                        transition-colors after:absolute after:left-1 after:top-1 after:h-4 after:w-4 after:rounded-full \
                        after:bg-white after:transition-transform peer-checked:bg-green-600 peer-checked:after:translate-x-5 \
                        peer-focus-visible:outline peer-focus-visible:outline-offset-2 \
                        peer-focus-visible:outline-blue-600 dark:bg-gray-600 dark:peer-checked:bg-green-500"
                    }
                />
            </label>
            <div>
                <AccountStatusBadge status={field.value} />
            </div>
        </fieldset>
    );
}

interface AccountStatusBadgeProps extends ComponentProps<"div"> {
    status: AccountStatus;
}
export function AccountStatusBadge({
    status,
    className,
    ...props
}: AccountStatusBadgeProps) {
    return (
        <div
            className={classNames(
                `px-4 py-0.5 font-semibold rounded-full grid text-center ${className ?? ""}`,
                {
                    "text-green-900 bg-green-200":
                        status === AccountStatusActive,
                    "text-gray-800 bg-gray-200":
                        status === AccountStatusDeactivated,
                },
            )}
            {...props}
        >
            <span
                className={classNames("row-1 col-1", {
                    invisible: status !== AccountStatusActive,
                })}
            >
                Active
            </span>
            <span
                className={classNames("row-1 col-1", {
                    invisible: status !== AccountStatusDeactivated,
                })}
            >
                Deactivated
            </span>
        </div>
    );
}
