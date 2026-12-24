import { useState } from "react";
import { toast } from "sonner";
import type { z } from "zod";
import { Notice } from "@/components/notice";
import { EmptyNote, Section } from "@/components/page";
import { Pages } from "@/components/pages";
import { TelegramLink } from "@/components/telegram-link";
import { Button } from "@/components/ui/button";
import { Table, TableBody, TableCell, TableRow } from "@/components/ui/table";
import { messageOf, useAction } from "@/hooks/use-action";
import { joined } from "@/lib/format";
import { isolated, t } from "@/lib/i18n";
import { ask, write } from "@/lib/service";
import { useSources } from "./queries";
import { discoverSchema, type SourcesKind } from "./schema";

type Suggestions = z.infer<typeof discoverSchema>;
type Suggestion = Suggestions["items"][number];

const SuggestionRow = ({ item, tag }: { item: Suggestion; tag: string }) => {
  const { refetch } = useSources();
  const { busy, start } = useAction<"add">();
  const { ref, title, score, members } = item;
  const add = async () => {
    await write("/panel/sources/discover_add", { ref, tag });
    toast(t("Added"));
    await refetch();
  };
  return (
    <TableRow>
      <TableCell className="wrap-anywhere whitespace-normal">
        <div className="flex items-center gap-1 font-medium">
          <span>{title === "" ? ref : title}</span>
          <TelegramLink username={ref} />
        </div>
        <div className="text-xs text-muted-foreground">
          {joined([isolated(ref), String(score), t("{{count}} members", { count: members })])}
        </div>
      </TableCell>
      <TableCell className="text-end">
        <Button
          size="sm"
          variant="ghost"
          // A channel behind an invite link cannot be read without joining it.
          disabled={ref.startsWith("+")}
          loading={busy !== null}
          onClick={() => {
            start("add", add);
          }}
        >
          {t("Add")}
        </Button>
      </TableCell>
    </TableRow>
  );
};

/** Channels that other people marked as useful. */
export const Discover = ({ kind }: { kind: SourcesKind }) => {
  const tag = kind === "news" ? "news" : "direct-file";
  const [found, setFound] = useState<Suggestions | null>(null);
  const [problem, setProblem] = useState("");
  const { busy, start } = useAction<"search">();

  const search = (page: number) => {
    start("search", async () => {
      setProblem("");
      try {
        setFound(await ask("/panel/sources/discover", { tag, page }, discoverSchema));
      } catch (error) {
        setProblem(messageOf(error));
      }
    });
  };

  return (
    <Section
      title={t("Suggested channels")}
      text={t("Channels other people have marked for this")}
      actions={
        <Button
          size="sm"
          variant="outline"
          loading={busy !== null}
          onClick={() => {
            search(1);
          }}
        >
          {t("Search")}
        </Button>
      }
    >
      {problem !== "" && <Notice tone="bad">{problem}</Notice>}
      {found && found.items.length > 0 && (
        <Table>
          <TableBody>
            {found.items.map((item) => (
              <SuggestionRow key={item.ref} item={item} tag={tag} />
            ))}
          </TableBody>
        </Table>
      )}
      {found?.items.length === 0 && problem === "" && (
        <EmptyNote>{t("Nothing on this page.")}</EmptyNote>
      )}
      {found && found.pages > 1 && (
        <Pages page={found.page} pages={found.pages} disabled={busy !== null} onPage={search} />
      )}
    </Section>
  );
};
