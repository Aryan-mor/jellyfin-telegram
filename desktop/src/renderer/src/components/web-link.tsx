import { ExternalLink } from "lucide-react";
import type { ReactNode } from "react";
import { toast } from "sonner";
import { messageOf } from "@/hooks/use-action";

const LINK = "inline-flex items-center gap-1 font-medium underline-offset-4 hover:underline";

const open = (action: Promise<void>) => {
  action.catch((error: unknown) => {
    toast.error(messageOf(error));
  });
};

interface LinkProps {
  children: ReactNode;
}

/** Opens a web site in the browser. */
export const WebLink = ({ url, children }: LinkProps & { url: string }) => (
  <button
    type="button"
    className={LINK}
    onClick={() => {
      open(window.desktop.openLink(url));
    }}
  >
    {children}
    <ExternalLink className="size-3" />
  </button>
);

/** Opens a page of the service, such as the web player, in the browser. */
export const AppLink = ({ path, children }: LinkProps & { path: string }) => (
  <button
    type="button"
    className={LINK}
    onClick={() => {
      open(window.desktop.openOnService(path));
    }}
  >
    {children}
    <ExternalLink className="size-3" />
  </button>
);
