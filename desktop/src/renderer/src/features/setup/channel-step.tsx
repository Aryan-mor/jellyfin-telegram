import { useState } from "react";
import { BigChoice } from "@/components/big-choice";
import { Field } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ask } from "@/lib/service";
import { foundSchema, type Found } from "./schema";
import { Step } from "./step";

interface ChannelStepProps {
  onExisting: (found: Found, channel: string) => void;
  onNew: () => void;
}

/** Uses a channel the account already has, or goes on to make a new one. */
export const ChannelStep = ({ onExisting, onNew }: ChannelStepProps) => {
  const { busy, start } = useAction<"use">();
  const [channel, setChannel] = useState("");
  const useChannel = async () => {
    onExisting(await ask("/setup/auto/existing", { channel }, foundSchema), channel);
  };
  return (
    <Step
      title={t("Channel")}
      text={t("Use a channel this account already has, or make a new private one.")}
    >
      <BigChoice
        title={t("Create a channel automatically")}
        text={t("A new private channel and playback bots are made for this account.")}
        disabled={busy !== null}
        onSelect={onNew}
      />
      <div className="space-y-3 rounded-lg border p-4">
        <Field
          label={t("I already have a channel")}
          hint={t("Paste a message link from the private library channel.")}
        >
          <Input
            dir="ltr"
            value={channel}
            disabled={busy !== null}
            placeholder="https://t.me/c/1234567890/5"
            onChange={(event) => {
              setChannel(event.target.value);
            }}
          />
        </Field>
        <Button
          className="w-full"
          disabled={channel.trim() === ""}
          loading={busy !== null}
          onClick={() => {
            start("use", useChannel);
          }}
        >
          {t("Use this channel")}
        </Button>
      </div>
    </Step>
  );
};
