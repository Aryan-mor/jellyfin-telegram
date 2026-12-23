import { Loader2 } from "lucide-react";
import { WindowFrame } from "./window-frame";

/** Fills the window while there is nothing else to show. */
export const WaitingScreen = ({ text }: { text: string }) => (
  <WindowFrame>
    <main role="status" className="flex min-h-full flex-col items-center justify-center gap-3 p-6">
      <Loader2 className="size-8 animate-spin text-muted-foreground" />
      <p className="text-sm text-muted-foreground">{text}</p>
    </main>
  </WindowFrame>
);
