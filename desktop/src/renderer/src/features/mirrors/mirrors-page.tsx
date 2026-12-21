import { useState } from "react";
import { toast } from "sonner";
import { EmptyNote, Page, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { Table, TableBody, TableHead, TableHeader, TableRow } from "@/components/ui/table";
import { useRefreshState } from "@/features/service/queries";
import type { MirrorKind } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { CreateMirror } from "./create-mirror";
import { KindPicks } from "./kind-picks";
import { MirrorRow } from "./mirror-row";

const AddExisting = ({ hasBot }: { hasBot: boolean }) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"add">();
  const [typed, setTyped] = useState("");
  const [kinds, setKinds] = useState<MirrorKind[]>(["movie", "series"]);
  const channel = typed.trim();
  const add = async () => {
    await write("/panel/mirrors/admin", { channel });
    await write("/panel/mirrors/add", { channel, kinds });
    setTyped("");
    toast(t("Mirror added"));
    await refresh();
  };
  return (
    <Section
      title={t("Add existing channel")}
      text={t(
        "A channel you already own. Every bot is made an admin there with your account, so nothing has to be done by hand.",
      )}
    >
      <Input
        dir="ltr"
        aria-label={t("Channel link")}
        value={typed}
        placeholder={t("https://t.me/c/1234567890/5 or @films")}
        onChange={(event) => {
          setTyped(event.target.value);
        }}
      />
      <KindPicks value={kinds} onChange={setKinds} />
      <div className="flex justify-end">
        <Button
          size="sm"
          disabled={channel === "" || !hasBot || kinds.length === 0}
          loading={busy !== null}
          onClick={() => {
            start("add", add);
          }}
        >
          {t("Add channel")}
        </Button>
      </div>
    </Section>
  );
};

export const MirrorsPage = () => {
  const { bots, mirrors } = useService();
  const hasBot = bots.some(({ connected }) => connected);
  return (
    <Page
      title={t("Mirrors")}
      text={t(
        "Each mirror is another channel. Choose which parts are copied there. The bots take turns posting them.",
      )}
    >
      <CreateMirror needsBot={!hasBot} />
      <Section>
        <Table>
          <TableHeader>
            <TableRow>
              <TableHead>{t("Channel")}</TableHead>
              <TableHead>{t("Parts")}</TableHead>
              <TableHead className="text-end">{t("Actions")}</TableHead>
            </TableRow>
          </TableHeader>
          <TableBody>
            {mirrors.map((mirror) => (
              <MirrorRow key={mirror.id} mirror={mirror} hasBot={hasBot} />
            ))}
          </TableBody>
        </Table>
        {mirrors.length === 0 && <EmptyNote>{t("No mirror yet.")}</EmptyNote>}
      </Section>
      <AddExisting hasBot={hasBot} />
    </Page>
  );
};
