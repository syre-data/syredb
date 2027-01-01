import Icon from "@/icon";
import type { ComponentProps } from "react";
import { Link } from "react-router";
import type { UUIDTypes } from "uuid";

interface Props extends ComponentProps<"div"> {
    userId: UUIDTypes;
    email: string;
    name?: string;
    mailto?: boolean;
}
export default function ({
    userId,
    email,
    name,
    mailto,
    className,
    ...props
}: Props) {
    if (name && name.trim()) {
        return (
            <div
                className={`flex gap-2 items-center ${className || ""}`}
                {...props}
            >
                <Link
                    to={`/user/${userId}`}
                    className="hover:underline"
                    title={email}
                >
                    {name.trim()}
                </Link>
                <EmailDisplay email={email} mailto={mailto} />
            </div>
        );
    } else {
        <div
            className={`flex gap-2 items-center ${className || ""}`}
            {...props}
        >
            <Link to={`/user/${userId}`} className="hover:underline">
                {email.trim()}
            </Link>
            <EmailDisplay email={email} mailto={mailto} />
        </div>;
    }
}

interface EmailDisplayProps {
    email: string;
    mailto?: boolean;
}
export function EmailDisplay({ email, mailto }: EmailDisplayProps) {
    return (
        mailto && (
            <a href={`mailto:${email}`} target="_blank">
                <Icon.Mail />
            </a>
        )
    );
}
