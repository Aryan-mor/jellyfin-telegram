import { DirectionProvider } from "@radix-ui/react-direction";
import { QueryClient, QueryClientProvider } from "@tanstack/react-query";
import { StrictMode } from "react";
import { createRoot } from "react-dom/client";
import { ConfirmHost } from "@/components/confirm";
import { Toaster } from "@/components/ui/sonner";
import { directionOf, useUiLanguage } from "@/lib/i18n";
import { syncWindowTheme } from "@/lib/theme";
import { App } from "./app";
import "./styles/index.css";

const client = new QueryClient({
  defaultOptions: { queries: { retry: false, refetchOnWindowFocus: false } },
});

const Root = () => (
  <DirectionProvider dir={directionOf(useUiLanguage())}>
    <App />
    <ConfirmHost />
    <Toaster />
  </DirectionProvider>
);

const container = document.getElementById("root");
if (!container) {
  throw new Error("The page has no root element.");
}
void syncWindowTheme();
createRoot(container).render(
  <StrictMode>
    <QueryClientProvider client={client}>
      <Root />
    </QueryClientProvider>
  </StrictMode>,
);
