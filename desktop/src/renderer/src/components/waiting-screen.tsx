import { Loader2 } from "lucide-react";

/** Fills the window while there is nothing else to show. */
export const WaitingScreen = ({ text }: { text: string }) => (
  <main role="status" className="flex min-h-svh flex-col items-center justify-center gap-3 p-6">
    <Loader2 className="size-8 animate-spin text-muted-foreground" />
    <p className="text-sm text-muted-foreground">{text}</p>
  </main>
);
