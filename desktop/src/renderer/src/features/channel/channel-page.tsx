import { useState } from "react";
import { toast } from "sonner";
import { ChannelName } from "@/components/channel-name";
import { Field, Page, Row, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { useRefreshState } from "@/features/service/queries";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { BotCheck, MAIN_CHANNEL } from "./bot-check";
import { IndexQuality } from "./index-quality";

const ReplaceForm = ({ onClose }: { onClose: () => void }) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"save">();
  const [channel, setChannel] = useState("");
  const save = () => {
    start("save", async () => {
      await write("/panel/settings", { channel });
      toast(t("Saved. Restart to use the new channel."));
      onClose();
      await refresh();
    });
  };
  return (
    <div className="space-y-3">
      <Field label={t("New channel")}>
        <Input
          dir="ltr"
          value={channel}
          placeholder={t("https://t.me/c/1234567890/5 or -100…")}
          onChange={(event) => {
            setChannel(event.target.value);
          }}
        />
      </Field>
      <div className="flex justify-end gap-2">
        <Button size="sm" variant="ghost" onClick={onClose}>
          {t("Cancel")}
        </Button>
        <Button size="sm" disabled={channel.trim() === ""} loading={busy !== null} onClick={save}>
          {t("Save")}
        </Button>
      </div>
    </div>
  );
};

const TelegramSearch = ({ on }: { on: boolean }) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"save">();
  return (
    <Section>
      <Row
        title={t("Telegram search")}
        text={t("Look up a requested title on Telegram and copy a file that is found.")}
      >
        <Switch
          aria-label={t("Telegram search")}
          checked={on}
          disabled={busy !== null}
          onCheckedChange={(checked) => {
            start("save", async () => {
              await write("/panel/search", { on: checked });
              await refresh();
            });
          }}
        />
      </Row>
    </Section>
  );
};

export const ChannelPage = () => {
  const { channelTitle, channelId, telegramSearch, indexQualities, indexSkipCam } = useService();
  const [replacing, setReplacing] = useState(false);
  return (
    <Page
      title={t("Main channel")}
      text={t(
        "The channel that holds the library. Replacing it is refused once files are indexed, because the library would point at the wrong messages.",
      )}
    >
      <Section
        title={t("Library channel")}
        actions={
          !replacing && (
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                setReplacing(true);
              }}
            >
              {t("Replace")}
            </Button>
          )
        }
      >
        <ChannelName name={channelTitle} id={channelId} />
        <BotCheck mirrorId={MAIN_CHANNEL} />
        {replacing && (
          <ReplaceForm
            onClose={() => {
              setReplacing(false);
            }}
          />
        )}
      </Section>
      <TelegramSearch on={telegramSearch} />
      <IndexQuality picked={indexQualities} skipCam={indexSkipCam} />
    </Page>
  );
};
