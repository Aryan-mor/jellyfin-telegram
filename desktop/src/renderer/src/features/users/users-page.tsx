import { Page } from "@/components/page";
import { BuiltInOnly } from "@/features/service/built-in-only";
import { t } from "@/lib/i18n";
import { AddUser } from "./add-user";
import { QuickConnectCard } from "./quick-connect-card";
import { UserTable } from "./user-table";

/** The people who watch, and their devices. */
export const UsersPage = () => (
  <Page title={t("Users")} text={t("Who may watch, and how their devices sign in.")}>
    <BuiltInOnly>
      {() => (
        <>
          <QuickConnectCard />
          <UserTable />
          <AddUser />
        </>
      )}
    </BuiltInOnly>
  </Page>
);
