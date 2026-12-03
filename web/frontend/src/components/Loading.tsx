import type { ComponentProps } from "react";

interface Props extends ComponentProps<"div"> {
    title?: string;
}
export default function ({ title, ...props }: Props) {
    return <div {...props}>{title ?? "Loading"}</div>;
}
