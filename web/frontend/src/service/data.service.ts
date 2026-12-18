import { uuidToString } from "@/common";
import { AppError } from "@/errors";
import * as types from "@/types";
import * as uuid from "uuid";

function dataTypesGetAll(): Promise<types.DataType[]> {
    return fetch("/api/data-types", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataType[];
    });
}

function dataTypeCreateTable(
    label: string,
    description: string,
    schema: uuid.UUIDTypes,
): Promise<uuid.UUIDTypes> {
    const params = new URLSearchParams();
    params.set("storage", types.DataStorageTable);
    const data = {
        label,
        description,
        schema: uuidToString(schema),
    };

    return fetch(`/api/data-type?${params}`, {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const body = (await res.json()) as types.ResourceCreated;
        return body.id;
    });
}

function dataTypeCreateFiles(
    label: string,
    description: string,
    sources: types.DataTypeSourceCreate[],
): Promise<uuid.UUIDTypes> {
    const params = new URLSearchParams();
    params.set("storage", types.DataStorageFiles);
    const data = {
        label,
        description,
        sources,
    };

    return fetch(`/api/data-type?${params}`, {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(data),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const body = (await res.json()) as types.ResourceCreated;
        return body.id;
    });
}

function dataTypeGet(
    data_type: uuid.UUIDTypes,
): Promise<types.DataTypeTable | types.DataTypeFiles> {
    const params = new URLSearchParams();
    params.append("id", data_type.toString());
    return fetch(`/api/data-type?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return await res.json();
    });
}

function dataTypeResources(
    data_type: uuid.UUIDTypes,
    dataLimit: number,
): Promise<types.DataTypeResources> {
    if (dataLimit < 0 || !Number.isInteger(dataLimit)) {
        throw new Error("invalid data limit");
    }

    const params = new URLSearchParams();
    params.append("id", data_type.toString());
    params.append("data-limit", dataLimit.toString());
    return fetch(`/api/data-type/resources?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return await res.json();
    });
}

function dataTypeUpdate(update: types.DataTypeUpdate): Promise<null> {
    return fetch(`/api/data-type`, {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function dataSchemasGetAll(): Promise<types.DataSchema[]> {
    return fetch("/api/data-schemas", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataSchema[];
    });
}

function downloadProjectDataAll(
    project: uuid.UUIDTypes,
    hierarchy: types.SaveDataHierarchy,
): Promise<null> {
    const params = new URLSearchParams();
    params.append("id", project.toString());
    params.append("hierarchy", hierarchy);
    return fetch(`/api/sample-data/project?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function downloadDataSingle(data: uuid.UUIDTypes): Promise<null> {
    const params = new URLSearchParams();
    params.append("id", uuidToString(data));
    return fetch(`/resource/data?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function downloadProjectData(
    project: uuid.UUIDTypes,
    data: uuid.UUIDTypes[],
): Promise<Blob> {
    return fetch("/resource/data", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ project, data }),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return await res.blob();
    });
}

function downloadDataSource(
    data: uuid.UUIDTypes,
    source: string,
): Promise<null> {
    const params = new URLSearchParams();
    params.append("data", uuidToString(data));
    params.append("source", source);
    return fetch(`/resource/data/source?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function downloadDataSourceIndex(
    data: uuid.UUIDTypes,
    source: string,
    index: number,
): Promise<null> {
    const params = new URLSearchParams();
    params.append("data", uuidToString(data));
    params.append("source", source);
    params.append("index", index.toString());
    return fetch(`/resource/data/source?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function dataSchemaCreate(
    schema: types.DataSchemaCreate,
): Promise<uuid.UUIDTypes> {
    interface ResponseOk {
        id: string;
    }

    return fetch("/api/data-schema", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(schema),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const body = (await res.json()) as ResponseOk;
        return body.id;
    });
}

function dataSchemaUpdate(update: types.DataSchemaUpdate): Promise<null> {
    return fetch("/api/data-schema", {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function parseDataFileToSchema(
    file: File,
    schema: types.DataSchemaField[],
): Promise<any> {
    switch (file.type) {
        case "text/csv":
            return parseDataFileToSchemaCsv(file, schema);
        default:
            throw new Error("invalid file type");
    }
}

async function parseDataFileToSchemaCsv(
    file: File,
    schema: types.DataSchemaField[],
) {
    return new Promise((resolve, reject) => {
        const reader = new FileReader();

        reader.onload = (_) => {
            let content;
            if (reader.result === null) {
                reject("NO_CONTENT");
                return;
            }

            if (reader.result instanceof ArrayBuffer) {
                content = reader.result.toString();
            } else {
                content = reader.result;
            }
            try {
                const parsed = parse_data_file_to_schema_csv(content, schema);
                resolve(parsed);
            } catch (err) {
                reject(err);
            }
        };
        reader.onerror = (e) => {
            console.error(e);
            throw new Error(`${e}`);
        };
        reader.readAsText(file);
    });
}

function parse_data_file_to_schema_csv(
    content: string,
    schema: types.DataSchemaField[],
) {
    if (content.length === 0) {
        throw new Error("NO_DATA");
    }

    const cols: string[][] = [];
    for (let idx = 0; idx < schema.length; idx++) {
        cols.push([]);
    }

    let lines = content.split("\n");
    for (let lidx = 0; lidx < lines.length; lidx++) {
        const line = lines[lidx]!;
        let values = line.split(",");
        if (values.length != schema.length) {
            throw new Error(
                `INVALID_DATA: line ${lidx}, expected ${schema.length} values, found ${values.length}`,
            );
        }

        values = values.map((value) => value.trim());
        for (let vidx = 0; vidx < values.length; vidx++) {
            cols[vidx]!.push(values[vidx]!);
        }
    }

    const parsed: any[][] = [];
    for (let idx = 0; idx < schema.length; idx++) {
        const values = cols[idx]!.map((value) =>
            parse_data_file_parse_string_to_value(value, schema[idx]!.DType),
        );

        parsed.push(values);
    }

    return parsed;
}

function parse_data_file_parse_string_to_value(
    value: string,
    dtype: types.ValueType,
): any {
    switch (dtype) {
        case types.ValueTypeString:
            return value;
        case types.ValueTypeInt:
            return parseInt(value);
        case types.ValueTypeUint:
            const parsed = parseInt(value);
            if (parsed < 0) {
                throw new Error(
                    `INVALID_DATA expected usigned integer got ${parsed}`,
                );
            }
            return parsed;
        case types.ValueTypeFloat:
            return parseFloat(value);
        case types.ValueTypeBoolean:
            return value === "true";
        case types.ValueTypeTimestamp:
            return new Date(value);
    }
}

function dataSchemaResourcesGet(
    data_schema_id: uuid.UUIDTypes,
): Promise<types.DataSchemaResources> {
    const params = new URLSearchParams();
    params.append("id", uuidToString(data_schema_id));
    return fetch(`/api/data-schema?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataSchemaResources;
    });
}

function dataTypeTransformsGetAll(): Promise<types.DataTypeTransform[]> {
    return fetch("/api/data-type-transforms", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataTypeTransform[];
    });
}

function dataTypeTransformCreate(data: FormData): Promise<uuid.UUIDTypes> {
    return fetch("/api/data-type-transform", {
        credentials: "same-origin",
        method: "post",
        body: data,
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const body = (await res.json()) as types.ResourceCreated;
        return body.id;
    });
}

// # Notes
// + `Sources` keys should be UUIDs
export interface DataIngest {
    Type: uuid.UUIDTypes;
    Timestamp: Date;
    Visibility: types.Visibility;
    Properties: types.Property[];
    Notes: types.DataNoteCreate[];
    Values?: Record<string, any>;
    Sources?: Record<string, any>;
}

function projectDataCreate(
    project: uuid.UUIDTypes,
    data: DataIngest[],
    labels: string[],
    sourceFiles: [string, File | FileList][],
): Promise<uuid.UUIDTypes[]> {
    const params = new URLSearchParams();
    params.set("project", uuidToString(project));

    const body = new FormData();
    body.set("data", JSON.stringify(data));
    body.set("project_labels", JSON.stringify(labels));
    for (const [key, file] of sourceFiles) {
        if (file instanceof FileList) {
            for (const f of file) {
                body.append(key, f);
            }
        } else {
            body.set(key, file);
        }
    }

    return fetch(`/api/data?${params}`, {
        credentials: "same-origin",
        method: "post",
        body,
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const resources = (await res.json()) as types.ResourceCreatedMultiple;
        return resources.ids as uuid.UUIDTypes[];
    });
}

function orphanedData(): Promise<types.OrphanedDataResources> {
    return fetch("/api/data/orphaned", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const data = (await res.json()) as types.OrphanedDataResources;
        data.Data.forEach((datum) => {
            datum.Data.Timestamp = new Date(datum.Data.Timestamp);
        });

        return data;
    });
}

function dataGet(data_id: uuid.UUIDTypes): Promise<types.DataResources> {
    const params = new URLSearchParams();
    params.set("id", uuidToString(data_id));
    return fetch(`/api/data?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const data = (await res.json()) as types.DataResources;
        data.Data.Timestamp = new Date(data.Data.Timestamp);
        return data;
    });
}

function dataUpdate(update: types.DataUpdate): Promise<null> {
    return fetch("/api/data", {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function dataResourcesUpdate(
    update: types.DataResourcesUpdate,
): Promise<types.DataResourcesUpdateResult> {
    return fetch("/api/data/resources", {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataResourcesUpdateResult;
    });
}

function dataOrigins(): Promise<types.DataOriginRx[]> {
    return fetch("/api/data-origins", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataOriginRx[];
    });
}

function dataOriginById(
    data_origin_id: uuid.UUIDTypes,
): Promise<types.DataOriginRx> {
    const params = new URLSearchParams();
    params.set("id", uuidToString(data_origin_id));
    return fetch(`/api/data-origin?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataOriginRx;
    });
}

function dataOriginCreate(origin: types.DataOriginCreate): Promise<null> {
    return fetch("/api/data-origin", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(origin),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function dataOriginUpdate(update: types.DataOriginRx): Promise<null> {
    return fetch("/api/data-origin", {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function dataValues(data: uuid.UUIDTypes): Promise<any> {
    const params = new URLSearchParams();
    params.set("id", uuidToString(data));
    return fetch(`/api/data/values?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return await res.json();
    });
}

function dataPreview(data: uuid.UUIDTypes): Promise<types.DataValuesPreview> {
    const params = new URLSearchParams();
    params.set("id", uuidToString(data));
    return fetch(`/api/data/values/preview?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataValuesPreview;
    });
}

function propertiesUpdate(update: types.DataPropertiesUpdate): Promise<null> {
    return fetch(`/api/data/properties`, {
        credentials: "same-origin",
        method: "put",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify(update),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function notesCreate(
    data: uuid.UUIDTypes,
    notes: types.DataNoteCreate[],
): Promise<null> {
    return fetch(`/api/data/notes`, {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ Id: uuidToString(data), Notes: notes }),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return null;
    });
}

function query(query: string): Promise<uuid.UUIDTypes[]> {
    return fetch("/api/data/query", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ query }),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as uuid.UUIDTypes[];
    });
}

function projectDataQueryFilter(
    project: uuid.UUIDTypes,
    query: string,
): Promise<uuid.UUIDTypes[]> {
    return fetch("/api/project/data/query", {
        credentials: "same-origin",
        method: "post",
        headers: { "Content-Type": "application/json" },
        body: JSON.stringify({ project, query }),
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as uuid.UUIDTypes[];
    });
}

function recentData(limit?: number): Promise<types.RecentDataResources> {
    const params = new URLSearchParams();
    if (limit) {
        params.set("limit", limit.toString());
    }

    return fetch(`/api/data/recent?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        const data = (await res.json()) as types.RecentDataResources;
        data.Data.forEach((datum) => {
            datum.Data.Timestamp = new Date(datum.Data.Timestamp);
        });

        return data;
    });
}

function dataStats(): Promise<types.DataStats> {
    return fetch("/api/data/stats", {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataStats;
    });
}

interface DataScanOptions {
    limit: number;
    offset?: number;
    orderBy?: types.OrderClause[];
    query?: string;
}
function dataScan({
    limit,
    offset,
    orderBy,
    query,
}: DataScanOptions): Promise<types.DataScanResources> {
    const params = new URLSearchParams();
    params.set("limit", limit.toString());
    if (offset !== undefined) {
        params.set("offset", offset.toString());
    }
    if (orderBy !== undefined) {
        for (const clause of orderBy) {
            params.append("orderby", `${clause.Column}:${clause.Direction}`);
        }
    }
    if (query !== undefined && query !== "") {
        params.set("query", query);
    }
    return fetch(`/api/data/scan?${params}`, {
        credentials: "same-origin",
    }).then(async (res) => {
        if (!res.ok) {
            const data = (await res.json()) as types.AppError;
            throw new AppError(res.status, data);
        }

        return (await res.json()) as types.DataScanResources;
    });
}

export default {
    dataTypesGetAll,
    dataTypeCreateTable,
    dataTypeCreateFiles,
    dataTypeGet,
    dataTypeResources,
    dataTypeUpdate,
    dataSchemaCreate,
    dataSchemaUpdate,
    dataSchemasGetAll,
    dataSchemaResourcesGet,
    downloadProjectDataAll,
    downloadDataSingle,
    downloadProjectData,
    downloadDataSource,
    downloadDataSourceIndex,
    parseDataFileToSchema,
    dataTypeTransformCreate,
    dataTypeTransformsGetAll,
    projectDataCreate,
    orphanedData,
    dataGet,
    dataUpdate,
    dataResourcesUpdate,
    dataOrigins,
    dataOriginById,
    dataOriginCreate,
    dataOriginUpdate,
    dataValues,
    dataPreview,
    propertiesUpdate,
    notesCreate,
    query,
    projectDataQueryFilter,
    recentData,
    dataStats,
    dataScan,
};
