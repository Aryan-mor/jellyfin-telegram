import { useSearchParams } from "react-router";
import { EmptyNote, ErrorNote, Page, Section } from "@/components/page";
import { Pages } from "@/components/pages";
import { Button } from "@/components/ui/button";
import { TableRow } from "@/components/ui/table";
import { BotHandle } from "@/features/service/bot-handle";
import { accountName, botName } from "@/features/service/names";
import type { BotCounters } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { messageOf } from "@/hooks/use-action";
import { ago, traffic } from "@/lib/format";
import { t } from "@/lib/i18n";
import { cn } from "@/lib/utils";
import { secondsToWait } from "./bot-state";
import { EventCells } from "./event-cells";
import { LogTable } from "./log-table";
import { LogTabs } from "./log-tabs";
import { useEvents, type Actor } from "./queries";

type Choice = Actor & { name: string; username: string };

interface PickerProps {
  title: string;
  empty: string;
  choices: Choice[];
  picked?: Choice;
  onPick: (choice: Choice) => void;
}

const Picker = ({ title, empty, choices, picked, onPick }: PickerProps) => (
  <div className="space-y-1">
    <div className="px-2 text-xs font-medium text-muted-foreground">{title}</div>
    {choices.map((choice) => {
      const selected = picked?.kind === choice.kind && picked.id === choice.id;
      if (choice.kind === "bot") {
        return (
          <div
            key={choice.id}
            className={cn(
              "relative flex h-8 w-full items-center rounded-md px-3 text-sm font-medium",
              selected
                ? "bg-secondary text-secondary-foreground"
                : "hover:bg-accent hover:text-accent-foreground",
            )}
          >
            <button
              type="button"
              className="absolute inset-0 rounded-md"
              aria-label={choice.name}
              aria-pressed={selected}
              onClick={() => {
                onPick(choice);
              }}
            />
            <span className="relative z-10 truncate">
              <BotHandle name={choice.username} id={choice.id} />
            </span>
          </div>
        );
      }
      return (
        <Button
          key={choice.id}
          size="sm"
          variant={selected ? "secondary" : "ghost"}
          className="w-full justify-start"
          onClick={() => {
            onPick(choice);
          }}
        >
          <span className="truncate">{choice.name}</span>
        </Button>
      );
    })}
    {choices.length === 0 && <p className="px-2 text-sm text-muted-foreground">{empty}</p>}
  </div>
);

const Counters = ({ counters }: { counters: BotCounters }) => {
  const { reads, readBytes, writes, failures, floods, last } = counters;
  const waiting = secondsToWait(counters);
  const items = [
    { name: t("Blocks read"), value: String(reads) },
    { name: t("Data read"), value: traffic(readBytes) },
    { name: t("Channel calls"), value: String(writes) },
    { name: t("Refused"), value: String(failures) },
    { name: t("Flood waits"), value: String(floods) },
    { name: t("Last work"), value: last > 0 ? ago(last) : "–" },
  ];
  return (
    <div className="space-y-2">
      <dl className="grid grid-cols-2 gap-x-6 gap-y-2 sm:grid-cols-3">
        {items.map(({ name, value }) => (
          <div key={name}>
            <dt className="text-xs text-muted-foreground">{name}</dt>
            <dd className="text-sm font-medium tabular-nums">{value}</dd>
          </div>
        ))}
      </dl>
      <p className="text-xs text-muted-foreground">
        {waiting > 0 && `${t("Resting for {{n}} s after a flood wait.", { n: waiting })} `}
        {t("Counted since the service started.")}
      </p>
    </div>
  );
};

interface EventsProps {
  choice: Choice;
  page: number;
  onPage: (page: number) => void;
}

const Events = ({ choice, page, onPage }: EventsProps) => {
  const { data, error } = useEvents(choice, page);
  const { bots } = useService();
  const counters =
    choice.kind === "bot" ? bots.find(({ id }) => id === choice.id)?.counters : undefined;
  return (
    <Section
      title={
        choice.kind === "bot" ? <BotHandle name={choice.username} id={choice.id} /> : choice.name
      }
      text={data && t("{{n}} events", { n: data.total })}
      actions={data && <Pages page={page} pages={Math.max(1, data.pages)} onPage={onPage} />}
    >
      {counters && <Counters counters={counters} />}
      {error && <ErrorNote>{messageOf(error)}</ErrorNote>}
      {data && data.items.length > 0 && (
        <LogTable columns={[t("When"), t("Action"), t("Detail"), t("Result")]}>
          {data.items.map((event) => (
            <TableRow key={event.id}>
              <EventCells event={event} />
            </TableRow>
          ))}
        </LogTable>
      )}
      {data?.items.length === 0 && <EmptyNote>{t("Nothing here yet.")}</EmptyNote>}
    </Section>
  );
};

export const LogDetailsPage = () => {
  const { bots, telegram } = useService();
  const [params, setParams] = useSearchParams();
  const accountChoices = telegram.map((account): Choice => ({
    kind: "account",
    id: account.userId,
    name: accountName(account),
    username: "",
  }));
  const botChoices = bots.map((bot): Choice => ({
    kind: "bot",
    id: bot.id,
    name: botName(bot),
    username: bot.name,
  }));
  const picked = [...accountChoices, ...botChoices].find(
    ({ kind, id }) => kind === params.get("kind") && String(id) === params.get("id"),
  );
  const show = ({ kind, id }: Choice, page = 1) => {
    setParams({ kind, id: String(id), page: String(page) });
  };
  return (
    <Page title={t("Logs")} text={t("Pick an account or a bot to see what it did.")}>
      <LogTabs />
      <div className="grid items-start gap-4 md:grid-cols-[14rem_1fr]">
        <Section>
          <Picker
            title={t("Accounts")}
            empty={t("No Telegram account is signed in.")}
            choices={accountChoices}
            picked={picked}
            onPick={show}
          />
          <Picker
            title={t("Bots")}
            empty={t("No bots yet.")}
            choices={botChoices}
            picked={picked}
            onPick={show}
          />
        </Section>
        {picked ? (
          <Events
            choice={picked}
            page={Math.max(1, Number(params.get("page") ?? 1))}
            onPage={(page) => {
              show(picked, page);
            }}
          />
        ) : (
          <Section>
            <EmptyNote>{t("Pick an account or a bot.")}</EmptyNote>
          </Section>
        )}
      </div>
    </Page>
  );
};
