import { uuidToString } from "@/common";
import { AppError } from "@/errors";
import type {
    DataTypeTransform,
    AppError as TAppError,
    ResourceCreated,
    DataTypeTransformResources,
    DataTypeTransformEditForm,
    RevisionCreated,
    DataTypeTransformEditData,
} from "@/types";
import type { UUIDTypes } from "uuid";

function dataTypeTransformsGetAll(): Promise<DataTypeTransform[]> {
    return fetch("/api/data-type-transforms", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as TAppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as DataTypeTransform[];
    });
}

function dataTypeTransformCreate(data: FormData): Promise<UUIDTypes> {
    return fetch("/api/data-type-transform", {
        credentials: "same-origin",
        method: "post",
        body: data,
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as TAppError;
            throw new AppError(res.status, data);
        }

        const body = (await res.json()) as ResourceCreated;
        return body.id;
    });
}

function dataTypeTransformResources(
    transform: UUIDTypes,
): Promise<DataTypeTransformResources> {
    const params = new URLSearchParams();
    params.set("id", uuidToString(transform));
    return fetch(`/api/data-type-transform?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as TAppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as DataTypeTransformResources;
    });
}

function dataTypeTransformEdit(
    update: DataTypeTransformEditData,
    file: File | null,
): Promise<number> {
    const body = new FormData();
    body.set("update", JSON.stringify(update));
    if (file) {
        body.set("file", file);
    }

    return fetch("/api/data-type-transform", {
        credentials: "same-origin",
        method: "put",
        body,
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as TAppError;
            throw new AppError(res.status, data);
        }

        const { revision } = (await res.json()) as RevisionCreated;
        return revision;
    });
}

export default {
    dataTypeTransformCreate,
    dataTypeTransformsGetAll,
    dataTypeTransformResources,
    dataTypeTransformEdit,
};
