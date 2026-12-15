import { AppError } from "@/errors";
import * as types from "@/types";
import type { UUIDTypes } from "uuid";

function userProjects(): Promise<types.ProjectWithUserPermission[]> {
    return fetch("/api/projects", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.ProjectWithUserPermission[];
    });
}

function projectCreate(project: types.ProjectCreate): Promise<UUIDTypes> {
    return fetch("/api/project", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(project),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const body = (await res.json()) as types.ResourceCreated;
        return body.id;
    });
}

function projectResources(project: UUIDTypes): Promise<types.ProjectResources> {
    const params = new URLSearchParams();
    params.set("project", project.toString());
    return fetch(`/api/project/resources?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.ProjectResources;
    });
}

function projectWithUserPermission(
    project: UUIDTypes,
): Promise<types.ProjectWithUserPermission> {
    const params = new URLSearchParams();
    params.set("id", project.toString());
    return fetch(`/api/project?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.ProjectWithUserPermission;
    });
}

function projectUpdate(
    project: UUIDTypes,
    update: types.ProjectUpdate,
): Promise<null> {
    return fetch("/api/project", {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ project, update }),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function projectUserPermissions(
    project: UUIDTypes,
): Promise<types.ProjectUserPermissions> {
    const params = new URLSearchParams();
    params.set("id", project.toString());
    return fetch(`/api/project/user-permissions?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.ProjectUserPermissions;
    });
}

function projectUserPermissionsUpdate(
    project: UUIDTypes,
    update: types.ProjectUserPermissionsUpdateDirectives,
): Promise<null> {
    const body = {
        Project: project,
        Update: update,
    } as types.ProjectUserPermissionsUpdate;

    return fetch(`/api/project/user-permissions`, {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(body),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function dataMembershipCreate(
    project: UUIDTypes,
    data: UUIDTypes,
    label?: string,
): Promise<null> {
    return fetch("/api/project/data", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ project, data, label }),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function hasPermission(
    needle: types.ProjectPermission,
    haystack: types.ProjectPermission[],
): boolean {
    return (
        haystack.includes(types.ProjectPermissionOwner) ||
        haystack.includes(needle)
    );
}

export default {
    userProjects,
    projectCreate,
    projectResources,
    projectWithUserPermission,
    projectUpdate,
    projectUserPermissions,
    projectUserPermissionsUpdate,
    hasPermission,
    dataMembershipCreate,
};
