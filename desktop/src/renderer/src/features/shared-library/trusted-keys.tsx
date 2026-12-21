import { useState } from "react";
import { z } from "zod";
import { confirm } from "@/components/confirm";
import { Notice } from "@/components/notice";
import { EmptyNote, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import type { SharedLibrary } from "@/features/service/schema";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { ask } from "@/lib/service";
import { useSharedLibraryAction } from "./use-shared-library-action";

type TrustedKey = SharedLibrary["trusted"][number];

const foundSchema = z.object({ fingerprint: z.string() });

const KeyRow = ({ trusted }: { trusted: TrustedKey }) => {
  const act = useSharedLibraryAction();
  const { busy, start } = useAction<"remove">();
  const { fingerprint, manual, verified, wrong } = trusted;

  const remove = async () => {
    const agreed = await confirm({
      title: t("Stop trusting this key?"),
      text: t("Posts signed with it are no longer believed."),
      button: t("Remove"),
      danger: true,
    });
    if (agreed) {
      await act("trust_remove", { fingerprint });
    }
  };

  return (
    <TableRow>
      <TableCell>
        <code className="text-xs">{fingerprint}</code>
        {manual && <div className="text-xs text-muted-foreground">{t("trusted by hand")}</div>}
      </TableCell>
      <TableCell className="space-x-1">
        <StatusBadge tone="ok">{t("{{count}} right", { count: verified })}</StatusBadge>
        {wrong > 0 && (
          <StatusBadge tone="bad">{t("{{count}} wrong", { count: wrong })}</StatusBadge>
        )}
      </TableCell>
      <TableCell className="text-end">
        {manual && (
          <Button
            size="sm"
            variant="destructive"
            loading={busy !== null}
            onClick={() => {
              start("remove", remove);
            }}
          >
            {t("Remove")}
          </Button>
        )}
      </TableCell>
    </TableRow>
  );
};

const TrustByHand = () => {
  const act = useSharedLibraryAction();
  const { busy, start } = useAction<"look-up" | "trust">();
  const [name, setName] = useState("");
  const [found, setFound] = useState("");
  const username = name.trim();

  const lookUp = async () => {
    const { fingerprint } = await ask("/panel/forum/trust_lookup", { username }, foundSchema);
    setFound(fingerprint);
  };
  const trust = async () => {
    await act("trust_add", { username });
    setName("");
    setFound("");
  };

  return (
    <>
      <div className="flex gap-2">
        <Input
          dir="ltr"
          aria-label={t("Bot")}
          value={name}
          placeholder="@librarybot"
          onChange={(event) => {
            setName(event.target.value);
            setFound("");
          }}
        />
        <Button
          variant="outline"
          disabled={username === ""}
          loading={busy === "look-up"}
          onClick={() => {
            start("look-up", lookUp);
          }}
        >
          {t("Look up")}
        </Button>
      </div>
      {found !== "" && (
        <Notice
          action={
            <Button
              size="sm"
              loading={busy === "trust"}
              onClick={() => {
                start("trust", trust);
              }}
            >
              {t("Trust this key")}
            </Button>
          }
        >
          {t("Fingerprint")} <code>{found}</code>.{" "}
          {t("Trust it only if it matches what the other installation shows.")}
        </Notice>
      )}
    </>
  );
};

/** The other installations whose posts this one believes. */
export const TrustedKeys = ({ keys }: { keys: TrustedKey[] }) => (
  <Section
    title={t("Trusted installations")}
    text={t(
      "A key is believed once its posts have been checked against their files. Add one by hand by looking up the bot of the other installation.",
    )}
  >
    {keys.length > 0 ? (
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t("Key")}</TableHead>
            <TableHead>{t("Checked")}</TableHead>
            <TableHead />
          </TableRow>
        </TableHeader>
        <TableBody>
          {keys.map((trusted) => (
            <KeyRow key={trusted.fingerprint} trusted={trusted} />
          ))}
        </TableBody>
      </Table>
    ) : (
      <EmptyNote>{t("No other installation has posted yet.")}</EmptyNote>
    )}
    <TrustByHand />
  </Section>
);
