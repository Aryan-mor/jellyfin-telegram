import { useState } from "react";
import { toast } from "sonner";
import { z } from "zod";
import { confirm } from "@/components/confirm";
import { EmptyNote, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody } from "@/components/ui/table";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ask, write } from "@/lib/service";
import { flag } from "@/lib/service-schema";
import { ChannelRow } from "./channel-row";
import { setSourcesOn, sourceActionPath, useSources } from "./queries";
import type { SourcesView } from "./view";

const addedSchema = z.object({ source: z.object({ noForwards: flag }).nullish() });

// The service starts the work after it answers, so the list is read again a moment later.
const STARTS_AFTER_MS = 1200;

const CheckButtons = () => {
  const { refetch } = useSources();
  const { busy, start } = useAction<"check" | "rescan">();
  const tell = async (path: string, message: string) => {
    await write(path);
    toast(message);
    setTimeout(() => void refetch(), STARTS_AFTER_MS);
  };
  return (
    <>
      <Button
        size="sm"
        variant="outline"
        disabled={busy !== null}
        onClick={() => {
          start("check", () => tell("/panel/sources/check", t("Checking")));
        }}
      >
        {t("Check now")}
      </Button>
      <Button
        size="sm"
        variant="outline"
        disabled={busy !== null}
        onClick={() => {
          start("rescan", () =>
            tell("/panel/sources/rescan", t("Every channel will be looked at again")),
          );
        }}
      >
        {t("Look again")}
      </Button>
    </>
  );
};

const AddChannel = ({ kind, isOn }: { kind: SourcesView["kind"]; isOn: boolean }) => {
  const { refetch } = useSources();
  const { busy, start } = useAction<"add">();
  const [typed, setTyped] = useState("");
  const channel = typed.trim();

  const offerToTurnOn = async () => {
    const agreed = await confirm({
      title: kind === "news" ? t("Turn news channels on?") : t("Turn direct file channels on?"),
      text: t("The channel is saved. Nothing is copied until this is on."),
      button: t("Turn on"),
    });
    if (agreed) {
      await setSourcesOn(kind, true);
      await refetch();
    }
  };

  const add = async () => {
    const { source } = await ask(sourceActionPath(kind, "add"), { channel }, addedSchema);
    setTyped("");
    if (source?.noForwards === true) {
      toast.warning(t("Added, but its owner forbids copying files out of it."));
    } else {
      toast(t("Added"));
    }
    await refetch();
    if (!isOn) {
      await offerToTurnOn();
    }
  };

  return (
    <form
      className="flex gap-2"
      onSubmit={(event) => {
        event.preventDefault();
        start("add", add);
      }}
    >
      <Input
        dir="ltr"
        aria-label={t("Add channel")}
        value={typed}
        placeholder={t("@channel or -100…")}
        onChange={(event) => {
          setTyped(event.target.value);
        }}
      />
      <Button type="submit" disabled={channel === ""} loading={busy !== null}>
        {t("Add channel")}
      </Button>
    </form>
  );
};

/** The channels that are read, with a way to add one. */
export const ChannelList = ({ view }: { view: SourcesView }) => {
  const { kind, channels, running, settings } = view;
  return (
    <Section title={t("Channels")} actions={kind === "files" && <CheckButtons />}>
      <AddChannel kind={kind} isOn={settings.enabled} />
      <Table>
        <TableBody>
          {channels.map((source) => (
            <ChannelRow key={source.id} kind={kind} source={source} running={running} />
          ))}
        </TableBody>
      </Table>
      {channels.length === 0 && (
        <EmptyNote>
          {kind === "news" ? t("No news channel yet.") : t("No channel yet. Add one above.")}
        </EmptyNote>
      )}
    </Section>
  );
};
