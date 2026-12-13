import { Link } from "react-router";
import icon from "../icon";
import { Suspense, useContext, useOptimistic, useState } from "react";
import type { Dispatch, SetStateAction } from "react";
import { ErrorBoundary } from "react-error-boundary";
import type { FallbackProps } from "react-error-boundary";
import user_service from "@/service/user.service";
import { useSuspenseQuery } from "@tanstack/react-query";
import * as common from "../common";
import classNames from "classnames";
import { StandardError } from "@/components";
import {
    AccountStatusActive,
    DbPermissionUserCreate,
    type User,
} from "@/types";
import { MainNav, PageUsers } from "@/components/Nav";
import { Context } from "@/AppStateContext";
import Icon from "../icon";

export default function Users() {
    const ctx = useContext(Context);
    const canAddUsers = common.hasDbPermission(
        DbPermissionUserCreate,
        ctx.user.DbPermissions,
    );

    return (
        <div className="flex">
            <MainNav
                current={PageUsers}
                className="sticky top-0 h-screen py-2"
            />
            <main className="grow">
                <div className="flex gap-2 text-xl pt-2">
                    <div className="grow flex gap-2 px-4">
                        <h1 className="title">Users</h1>
                        <div>
                            {canAddUsers ? (
                                <Link
                                    to="/user/create"
                                    title="Add user"
                                    className="inline-block align-middle btn-cmd"
                                >
                                    <icon.Plus />
                                </Link>
                            ) : null}
                        </div>
                    </div>
                </div>
                <ErrorBoundary FallbackComponent={UserListError}>
                    <Suspense fallback={<Loading />}>
                        <UserList />
                    </Suspense>
                </ErrorBoundary>
            </main>
        </div>
    );
}

function Loading() {
    return <div className="text-center pt-2">Loading users</div>;
}

function UserListError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not get users"}
        />
    );
}

function UserList() {
    const [editing, setEditing] = useState<string | null>(null);
    const { data: users } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_USER_LIST],
        queryFn: user_service.users,
    });
    const [usersOptimistic, setUsersOptimistic] = useOptimistic<User[], User>(
        users,
        (users, user) => {
            return users.map((u) => (u.Id === user.Id ? user : u));
        },
    );

    return (
        <table className="table-std">
            <thead>
                <tr>
                    <th></th>
                    <th></th>
                    <th></th>
                    <th></th>
                </tr>
            </thead>
            <tbody>
                {usersOptimistic.map((user) => (
                    <UserItem
                        key={user.Id.toString()}
                        user={user}
                        editing={editing}
                        setEditing={setEditing}
                        setUsersOptimistic={setUsersOptimistic}
                    />
                ))}
            </tbody>
        </table>
    );
}

interface UserItemProps {
    user: User;
    editing: string | null;
    setEditing: Dispatch<SetStateAction<string | null>>;
    setUsersOptimistic: (action: User) => void;
}
function UserItem({ user }: UserItemProps) {
    return (
        <tr
            className={classNames({
                group: true,
                "text-secondary": user.AccountStatus != "active",
            })}
        >
            <th className="whitespace-nowrap font-semibold w-0">
                {user.Email}
            </th>
            <td className="whitespace-nowrap w-0">{user.Name}</td>
            <td>
                {user.AccountStatus === AccountStatusActive ? (
                    <Icon.CircleCheck
                        className="inline-block align-middle text-green-700"
                        title="Active"
                    />
                ) : (
                    <Icon.CircleX
                        className="inline-block align-middle"
                        title="Deactivated"
                    />
                )}
            </td>
            <td>
                <div className="invisible group-hover:visible flex gap-1">
                    <Link
                        to={`/user/${user.Id}`}
                        className="inline-block btn-cmd"
                    >
                        <icon.Eye />
                    </Link>
                    <Link
                        to={`/user/${user.Id}/edit`}
                        className="inline-block btn-cmd"
                    >
                        <icon.Pen />
                    </Link>
                </div>
            </td>
        </tr>
    );
}
