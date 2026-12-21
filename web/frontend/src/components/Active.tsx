import Icon from "@/icon";
import type { ComponentProps } from "react";

interface ActiveBadgeProps {
    active: boolean;
    className?: string;
}
export function ActiveBadge({ active, className }: ActiveBadgeProps) {
    if (active) {
        return (
            <Icon.CircleCheck
                title="Active"
                className={`text-syre-green-700 dark:text-syre-green-500 ${className ?? ""}`}
            />
        );
    } else {
        return (
            <Icon.CircleX
                title="Inactive"
                className={`text-secondary ${className ?? ""}`}
            />
        );
    }
}

interface ActiveFormToggleProps extends Omit<
    ComponentProps<"fieldset">,
    "onChange"
> {
    value: boolean;
    onChange: (active: boolean) => void;
    name?: string;
}

export default function ActiveFormToggle({
    value,
    onChange,
    name,
    className,
    ...props
}: ActiveFormToggleProps) {
    return (
        <fieldset
            className={`flex items-center gap-2 ${className ?? ""}`}
            {...props}
        >
            <label className="inline-flex cursor-pointer items-center">
                <input
                    type="checkbox"
                    name={name}
                    role="switch"
                    aria-label="Active"
                    aria-checked={value}
                    checked={value}
                    className="peer sr-only"
                    onChange={(event) => onChange(event.target.checked)}
                />
                <span
                    aria-hidden="true"
                    className={
                        "relative h-6 w-11 rounded-full bg-gray-300 transition-colors after:absolute after:left-1 \
                    after:top-1 after:h-4 after:w-4 after:rounded-full after:bg-white after:transition-transform \
                    peer-checked:bg-green-600 peer-checked:after:translate-x-5 peer-focus-visible:outline \
                    peer-focus-visible:outline-offset-2 peer-focus-visible:outline-blue-600 \
                    dark:bg-gray-600 dark:peer-checked:bg-green-500"
                    }
                />
            </label>
            <span aria-live="polite">{value ? "Active" : "Deactivated"}</span>
        </fieldset>
    );
}
