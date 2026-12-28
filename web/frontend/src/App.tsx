import { useReducer, Suspense } from "react";
import "./App.css";
import * as appStateCtx from "./AppStateContext";
import Home from "./home/Home";
import * as types from "@/types";
import {
    QueryClient,
    QueryClientProvider,
    useSuspenseQuery,
} from "@tanstack/react-query";
import type { FallbackProps } from "react-error-boundary";
import Loading from "./components/Loading";
import { ErrorBoundary } from "react-error-boundary";
import * as common from "@/common";
import user_service from "@/service/user.service";
import { StandardError } from "./components";
import { Toaster } from "sonner";
import { BrowserRouter } from "react-router";
import Icon from "./icon";

const queryClient = new QueryClient({
    defaultOptions: {
        queries: {
            retry: 0,
        },
    },
});

export default function App() {
    return (
        <div className="min-h-screen flex flex-col">
            <section className="grow">
                <QueryClientProvider client={queryClient}>
                    <BrowserRouter>
                        <ErrorBoundary FallbackComponent={AppError}>
                            <ProvideAppState>
                                <Home />
                                <Toaster />
                            </ProvideAppState>
                        </ErrorBoundary>
                    </BrowserRouter>
                </QueryClientProvider>
            </section>
            <footer className="py-2 bg-gray-200 dark:bg-gray-800">
                <div className="px-4">
                    <p>Send feedback to</p>
                    <p className="font-semibold flex gap-2 items-center">
                        <Icon.Mail className="inline" />
                        <a
                            href="mailto:info@syre.ai?subject=Feedback"
                            target="_blank"
                            className="hover:underline"
                        >
                            info@syre.ai
                        </a>
                    </p>
                </div>
            </footer>
        </div>
    );
}

function AppError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"An error occured"}
        />
    );
}

interface ProvideAppStateProps {
    children: any;
}
function ProvideAppState({ children }: ProvideAppStateProps) {
    const { data: user } = useSuspenseQuery({
        queryKey: [common.QUERY_KEY_USER],
        queryFn: user_service.get_user_by_jwt_token,
    });

    return (
        <ErrorBoundary FallbackComponent={LoadUserError}>
            <Suspense fallback={<Loading />}>
                <ProvideAppStateInner user={user}>
                    {children}
                </ProvideAppStateInner>
            </Suspense>
        </ErrorBoundary>
    );
}

function LoadUserError({ error, resetErrorBoundary }: FallbackProps) {
    return (
        <StandardError
            resetErrorBoundary={resetErrorBoundary}
            error={error as Error}
            title={"Could not get user"}
        />
    );
}

interface ProvideAppStateInnerProps {
    user: types.User;
    children: any;
}
function ProvideAppStateInner({ user, children }: ProvideAppStateInnerProps) {
    const [state, dispatch] = useReducer(
        appStateCtx.Reducer,
        new appStateCtx.State(user),
    );

    return (
        <appStateCtx.Context value={state}>
            <appStateCtx.Dispatch value={dispatch}>
                {children}
            </appStateCtx.Dispatch>
        </appStateCtx.Context>
    );
}
