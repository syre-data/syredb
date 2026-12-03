import type { ComponentProps } from "react";

interface Props extends ComponentProps<"div"> {
    email: string;
    name?: string;
    mailto?: boolean;
}
export default function ({ email, name, mailto, ...props }: Props) {
    if (name && name.trim()) {
        return (
            <div {...props}>
                <span>{name.trim()}</span>
                <span className="text-secondary pl-2">
                    &lt;
                    <EmailDisplay email={email} mailto={mailto} />
                    &gt;
                </span>
            </div>
        );
    } else {
        <div {...props}>
            <EmailDisplay email={email} mailto={mailto} />
        </div>;
    }
}

interface EmailDisplayProps {
    email: string;
    mailto?: boolean;
}
export function EmailDisplay({ email, mailto }: EmailDisplayProps) {
    if (mailto) {
        return (
            <a
                href={`mailto:${email}`}
                target="_blank"
                className="hover:underline"
            >
                {email}
            </a>
        );
    } else {
        return email;
    }
}
