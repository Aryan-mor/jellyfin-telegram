import { Notice } from "@/components/notice";
import { ErrorNote, Page } from "@/components/page";
import { useKinoInfo } from "@/features/service/kino-info";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { Discover } from "./discover";
import { RequestList } from "./request-list";

const Content = () => {
  const { data, error } = useKinoInfo();
  if (!data) {
    return error && <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data.standalone) {
    return (
      <Notice>
        {t("This service was set up with another media server. Requests need the one in Kino.")}
      </Notice>
    );
  }
  return (
    <>
      <Discover tmdbConfigured={data.tmdbConfigured} />
      <RequestList />
    </>
  );
};

/** What people asked for, from this app or from a player. */
export const RequestsPage = () => (
  <Page
    title={t("Requests")}
    text={t("Films and series people asked for, here or in Fladder and Streamyfin.")}
  >
    <Content />
  </Page>
);
