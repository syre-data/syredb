import Icon from "@/icon";
import userService from "@/service/user.service";
import type { User } from "@/types";
import { useForm } from "@tanstack/react-form";
import { Suspense, type ComponentProps, type SubmitEvent } from "react";
import { ErrorBoundary, type FallbackProps } from "react-error-boundary";

interface UserSearchProps extends ComponentProps<"form"> {
    onFilter: (users: User[], query: string) => void;
}

export default function (props: UserSearchProps) {
    return (
        <ErrorBoundary FallbackComponent={UserSearchError}>
            <Suspense>
                <UserSearch {...props} />
            </Suspense>
        </ErrorBoundary>
    );
}

function UserSearchError({ error, resetErrorBoundary }: FallbackProps) {
    console.error(error);
    return <div></div>;
}

function UserSearch({ onFilter, ...props }: UserSearchProps) {
    const form = useForm({
        defaultValues: {
            query: "",
        },
        onSubmit: async ({ value }) => {
            const users = await userService.queryUser(value.query, 25);
            onFilter(users, value.query);
        },
    });

    function onsubmit(e: SubmitEvent<HTMLFormElement>) {
        e.preventDefault();
        e.stopPropagation();
        form.handleSubmit();
    }

    return (
        <form onSubmit={onsubmit} {...props}>
            <form.Field name="query">
                {(field) => {
                    return (
                        <label className="flex gap-2 items-center">
                            <Icon.MagnifyingGlass />
                            <input
                                type="text"
                                className="input-basic"
                                onChange={(e) =>
                                    field.handleChange(
                                        e.target.value.trimStart(),
                                    )
                                }
                            />
                        </label>
                    );
                }}
            </form.Field>
        </form>
    );
}
