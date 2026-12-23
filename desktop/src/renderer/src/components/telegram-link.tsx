import { ExternalLink } from "lucide-react";
import { toast } from "sonner";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { telegramLink, type TelegramChat } from "@/lib/telegram-link";
import { cn } from "@/lib/utils";

/** A small icon that opens a channel, group or bot in Telegram. Shows nothing without an address. */
export const TelegramLink = ({ className, ...chat }: TelegramChat & { className?: string }) => {
  const url = telegramLink(chat);
  if (url === null) {
    return null;
  }
  const label = t("Open in Telegram");
  return (
    <button
      type="button"
      title={label}
      aria-label={label}
      data-url={url}
      className={cn(
        "inline-flex size-6 shrink-0 items-center justify-center rounded-md align-middle text-muted-foreground transition-colors hover:bg-accent hover:text-foreground focus-visible:ring-[3px] focus-visible:ring-ring/50 focus-visible:outline-none",
        className,
      )}
      onClick={(event) => {
        event.preventDefault();
        event.stopPropagation();
        window.desktop.openLink(url).catch((error: unknown) => {
          toast.error(messageOf(error));
        });
      }}
    >
      <ExternalLink className="size-3.5" />
    </button>
  );
};
