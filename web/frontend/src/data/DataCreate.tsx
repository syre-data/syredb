import { MouseButton } from "@/common";
import Icon from "@/icon";
import type { MouseEvent } from "react";
import { useNavigate } from "react-router";

export default function () {
    const navigate = useNavigate();
    function close(e: MouseEvent<HTMLButtonElement>) {
        if (e.button !== MouseButton.Primary) {
            return;
        }

        navigate(-1);
    }

    return (
        <div>
            <div className="flex justify-between px-4 pt-2">
                <h1 className="title">Create data</h1>
                <div>
                    <button
                        type="button"
                        className="btn-cmd"
                        onMouseDown={close}
                    >
                        <Icon.Close />
                    </button>
                </div>
            </div>
        </div>
    );
}
