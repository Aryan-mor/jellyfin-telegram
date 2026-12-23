import { toast } from "sonner";
import { ErrorNote, Row, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import { messageOf, useAction } from "@/hooks/use-action";
import { ago, traffic } from "@/lib/format";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { useBackup, useRefreshBackup, type Backup } from "./queries";

const lastBackup = ({ lastAt, size }: Backup) =>
  lastAt === ""
    ? t("No backup yet.")
    : t("Last backup: {{when}}, {{size}}.", {
        when: ago(Date.parse(lastAt) / 1000),
        size: traffic(size),
      });

/** The daily backup. The service keeps its key in Telegram, so nobody has to write one down. */
export const BackupCard = () => {
  const { data, error } = useBackup();
  const refresh = useRefreshBackup();
  const { busy, start } = useAction<"now" | "turn">();
  if (error) {
    return <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data) {
    return null;
  }
  const turn = async (on: boolean) => {
    await write("/panel/backup", { on });
    await refresh();
  };
  const backUp = async () => {
    try {
      await write("/panel/backup/now");
      toast(t("Backup sent to the channel"));
    } finally {
      await refresh();
    }
  };
  const label = t("Back up to Telegram every day");
  return (
    <Section
      title={t("Backup")}
      text={t(
        "Users, watched marks, favourites and requests are only on this disk. An encrypted copy goes to your library channel, and the last three stay there. Kino makes the key itself and keeps it in the Saved Messages of your Telegram account. Do not delete that message.",
      )}
    >
      <Row title={label} text={lastBackup(data)}>
        <Switch
          aria-label={label}
          checked={data.on}
          disabled={busy !== null}
          onCheckedChange={(on) => {
            start("turn", () => turn(on));
          }}
        />
      </Row>
      {data.error !== "" && <ErrorNote>{data.error}</ErrorNote>}
      {data.on && (
        <Button
          variant="outline"
          loading={busy === "now"}
          disabled={busy !== null}
          onClick={() => {
            start("now", backUp);
          }}
        >
          {t("Back up now")}
        </Button>
      )}
    </Section>
  );
};
