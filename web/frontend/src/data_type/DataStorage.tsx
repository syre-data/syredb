import Icon from "@/icon";
import {
    DataSourceCardinalityMultiple,
    DataSourceCardinalitySingle,
    DataStorageFiles,
    DataStorageTable,
    type DataSourceCardinality,
    type DataStorage,
} from "@/types";
import type { ComponentProps } from "react";

export function DataStorageBadgeTable({
    className,
    ...props
}: ComponentProps<"div">) {
    return (
        <div
            className={`flex gap-1 items-center px-2 py-0.5
                ${className ?? ""}`}
            {...props}
        >
            <Icon.Table />
            Table
        </div>
    );
}

export function DataStorageBadgeFiles({
    className,
    ...props
}: ComponentProps<"div">) {
    return (
        <div
            className={`flex gap-1 items-center px-2 py-0.5
                ${className ?? ""}`}
            {...props}
        >
            <Icon.Files />
            Files
        </div>
    );
}

interface DataStorageBadgeProps extends ComponentProps<"div"> {
    storage: DataStorage;
}
export function DataStorageBadge({
    storage,
    className,
    ...props
}: DataStorageBadgeProps) {
    switch (storage) {
        case DataStorageFiles:
            return (
                <DataStorageBadgeFiles
                    className={`rounded-full border bg-gray-100 text-gray-600 \
                        dark:bg-gray-700 dark:text-gray-200 ${className}`}
                    {...props}
                />
            );
        case DataStorageTable:
            return (
                <DataStorageBadgeTable
                    className={`rounded-full border bg-syre-blue-200 text-syre-blue-700 \
                        dark:bg-syre-blue-700 dark:text-white ${className}`}
                    {...props}
                />
            );
    }
}

interface DataStorageFormToggleProps {
    value: DataStorage;
    className?: string;
    onChange?: (storage: DataStorage) => void;
}
export function DataStorageFormToggle({
    value,
    className,
    onChange,
}: DataStorageFormToggleProps) {
    const iconClass =
        "text-secondary \
        bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-200 \
        peer-checked:bg-primary-700 dark:peer-checked:bg-primary-600 \
        peer-checked:text-white dark:peer-checked:text-black \
        transition-colors duration-200 ease-in-out\
        rounded block \
        h-full p-1 cursor-pointer";

    let parentClass = "flex";
    if (className) {
        parentClass += " " + className;
    }

    if (onChange === undefined) {
        onChange = (_) => {};
    }

    return (
        <fieldset className={parentClass}>
            <label
                className="rounded-l-full border-l border-t border-b cursor-pointer"
                title="Table storage"
            >
                <input
                    type="radio"
                    value={DataStorageTable}
                    checked={value === DataStorageTable}
                    className="hidden peer"
                    onChange={(_) => onChange(DataStorageTable)}
                />
                <span className="sr-only">Table storage</span>
                <DataStorageBadgeTable
                    className={`rounded-l-full ${iconClass}`}
                />
            </label>
            <label
                className="rounded-r-full border-r border-t border-b cursor-pointer"
                title="File storage"
            >
                <input
                    type="radio"
                    value={DataStorageFiles}
                    checked={value === DataStorageFiles}
                    className="hidden peer"
                    onChange={(_) => onChange(DataStorageFiles)}
                />
                <span className="sr-only">File storage</span>
                <DataStorageBadgeFiles
                    className={`rounded-r-full ${iconClass}`}
                />
            </label>
        </fieldset>
    );
}

export function DataSourceCardinalityBadgeSingle({
    className,
    ...props
}: ComponentProps<"div">) {
    return (
        <div
            className={`flex gap-1 items-center px-2 py-0.5
                ${className ?? ""}`}
            {...props}
        >
            <Icon.File />
            Single
        </div>
    );
}

export function DataSourceCardinalityBadgeMultiple({
    className,
    ...props
}: ComponentProps<"div">) {
    return (
        <div
            className={`flex gap-1 items-center px-2 py-0.5
                ${className ?? ""}`}
            {...props}
        >
            <Icon.Files />
            Multiple
        </div>
    );
}

interface DataSourceCardinalityBadgeProps extends ComponentProps<"div"> {
    cardinality: DataSourceCardinality;
}
export function DataSourceCardinalityBadge({
    cardinality,
    className,
    ...props
}: DataSourceCardinalityBadgeProps) {
    switch (cardinality) {
        case DataSourceCardinalitySingle:
            return (
                <DataSourceCardinalityBadgeSingle
                    className={`rounded-full border bg-gray-100 text-gray-600 \
                        dark:bg-gray-700 dark:text-gray-200 ${className}`}
                    {...props}
                />
            );
        case DataSourceCardinalityMultiple:
            return (
                <DataSourceCardinalityBadgeMultiple
                    className={`rounded-full border bg-syre-blue-200 text-syre-blue-700 \
                        dark:bg-syre-blue-700 dark:text-white ${className}`}
                    {...props}
                />
            );
    }
}

interface DataSourceCardinalityFormToggleProps {
    value: DataSourceCardinality;
    className?: string;
    onChange?: (storage: DataSourceCardinality) => void;
}
export function DataSourceCardinalityFormToggle({
    value,
    className,
    onChange,
}: DataSourceCardinalityFormToggleProps) {
    const iconClass =
        "text-secondary \
        bg-gray-100 text-gray-600 dark:bg-gray-700 dark:text-gray-200 \
        peer-checked:bg-primary-700 dark:peer-checked:bg-primary-600 \
        peer-checked:text-white dark:peer-checked:text-black \
        transition-colors duration-200 ease-in-out\
        rounded block \
        h-full p-1 cursor-pointer";

    let parentClass = "flex";
    if (className) {
        parentClass += " " + className;
    }

    if (onChange === undefined) {
        onChange = (_) => {};
    }

    return (
        <fieldset className={parentClass}>
            <label
                className="rounded-l-full border-l border-t border-b cursor-pointer"
                title="Single"
            >
                <input
                    type="radio"
                    value={DataSourceCardinalitySingle}
                    checked={value === DataSourceCardinalitySingle}
                    className="hidden peer"
                    onChange={(_) => onChange(DataSourceCardinalitySingle)}
                />
                <span className="sr-only">Single</span>
                <DataSourceCardinalityBadgeSingle
                    className={`rounded-l-full ${iconClass}`}
                />
            </label>
            <label
                className="rounded-r-full border-r border-t border-b cursor-pointer"
                title="Multiple"
            >
                <input
                    type="radio"
                    value={DataSourceCardinalityMultiple}
                    checked={value === DataSourceCardinalityMultiple}
                    className="hidden peer"
                    onChange={(_) => onChange(DataSourceCardinalityMultiple)}
                />
                <span className="sr-only">Multiple</span>
                <DataSourceCardinalityBadgeMultiple
                    className={`rounded-r-full ${iconClass}`}
                />
            </label>
        </fieldset>
    );
}
