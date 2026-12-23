import { useState } from "react";
import { EmptyNote, ErrorNote, Section } from "@/components/page";
import { Tabs, TabsContent, TabsList, TabsTrigger } from "@/components/ui/tabs";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { useRequests } from "./queries";
import { statusNames } from "./request-status";
import { RequestTable } from "./request-table";
import { REQUEST_STATUSES } from "./schema";

const FILTERS = ["all", ...REQUEST_STATUSES] as const;

/** Every request, with a tab for each status. */
export const RequestList = () => {
  const { data, error } = useRequests();
  const [filter, setFilter] = useState<string>("all");
  if (error) {
    return <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data) {
    return null;
  }
  const requestsIn = (tab: string) =>
    tab === "all" ? data.items : data.items.filter(({ status }) => status === tab);
  const names = { all: t("All"), ...statusNames() };
  const shown = requestsIn(filter);
  return (
    <Section title={t("Requests")}>
      <Tabs value={filter} onValueChange={setFilter}>
        <TabsList className="h-auto flex-wrap">
          {FILTERS.map((tab) => (
            <TabsTrigger key={tab} value={tab}>
              {names[tab]}
              <span className="text-xs text-muted-foreground tabular-nums">
                {requestsIn(tab).length}
              </span>
            </TabsTrigger>
          ))}
        </TabsList>
        <TabsContent value={filter}>
          {shown.length > 0 ? (
            <RequestTable requests={shown} />
          ) : (
            <EmptyNote>{t("No requests here. Search for a title above to add one.")}</EmptyNote>
          )}
        </TabsContent>
      </Tabs>
    </Section>
  );
};
