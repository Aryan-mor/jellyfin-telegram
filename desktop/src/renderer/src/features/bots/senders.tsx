import { useState } from "react";
import { toast } from "sonner";
import { Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useRefreshState } from "@/features/service/queries";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

/** Who may send a film to a bot, and how that works. */
export const Senders = ({ senders }: { senders: string[] }) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"save">();
  const [typed, setTyped] = useState("");
  const person = typed.trim();

  const save = async (people: string[]) => {
    await write("/panel/senders", { senders: people });
    toast(t("Saved"));
    await refresh();
  };

  return (
    <Section
      title={t("Send a video to a bot")}
      text={t(
        "Send a film or an episode to any of these bots in a private chat. The bot asks for its TMDB id, and the file goes into the library before everything that is waiting.",
      )}
    >
      <ol className="list-decimal space-y-1 ps-5 text-sm">
        <li>{t("Open a chat with one of the bots and press Start.")}</li>
        <li>{t("Send or forward the video. It has to be a file or a video, not a link.")}</li>
        <li>{t("Choose film or series, then send the TMDB id or the link of its TMDB page.")}</li>
        <li>{t("To correct a wrong id, reply to your video with the right one.")}</li>
      </ol>
      <p className="text-sm text-muted-foreground">
        {t(
          "The signed-in Telegram accounts may always send. Add other people here with their username or their numeric id. A bot ignores everyone else.",
        )}
      </p>
      <ul className="divide-y">
        {senders.map((sender) => (
          <li key={sender} className="flex items-center justify-between gap-4 py-1.5 text-sm">
            <span dir="ltr">{sender}</span>
            <Button
              size="sm"
              variant="ghost"
              disabled={busy !== null}
              onClick={() => {
                start("save", () => save(senders.filter((item) => item !== sender)));
              }}
            >
              {t("Remove")}
            </Button>
          </li>
        ))}
      </ul>
      <div className="flex gap-2">
        <Input
          dir="ltr"
          aria-label={t("Username or numeric id")}
          value={typed}
          placeholder="@name"
          onChange={(event) => {
            setTyped(event.target.value);
          }}
        />
        <Button
          disabled={person === ""}
          loading={busy !== null}
          onClick={() => {
            start("save", async () => {
              await save([...senders, person]);
              setTyped("");
            });
          }}
        >
          {t("Allow")}
        </Button>
      </div>
    </Section>
  );
};
