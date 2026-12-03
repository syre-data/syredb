import { AppError } from "@/errors";
import * as types from "@/types";

function dbPermissions(): Promise<types.DbPermissionRx[]> {
    return fetch("/api/app/db-permissions", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DbPermissionRx[];
    });
}

function projectPermissions(): Promise<types.ProjectPermissionRx[]> {
    return fetch("/api/app/project-permissions", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.ProjectPermissionRx[];
    });
}

export default {
    dbPermissions,
    projectPermissions,
};
