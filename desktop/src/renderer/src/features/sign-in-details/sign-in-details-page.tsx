import { CopyField } from "@/components/copy-field";
import { Page, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { AppLink } from "@/components/web-link";
import { appsOf } from "@/features/overview/apps";
import type { ServiceState } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";

const LoginRow = ({ login }: { login: ServiceState["accounts"][number] }) => (
  <div className="grid gap-3 py-3 md:grid-cols-[minmax(0,1fr)_11rem_13rem] md:items-start">
    <div className="min-w-0">
      <AppLink path={login.path}>{login.app}</AppLink>
      <div className="text-xs break-words text-muted-foreground">{login.note}</div>
    </div>
    {login.user === "" ? (
      <div className="md:col-span-2">
        <StatusBadge>{t("your own account")}</StatusBadge>
      </div>
    ) : (
      <>
        <CopyField label={t("User")} value={login.user} />
        <CopyField label={t("Password")} value={login.password} />
      </>
    )}
  </div>
);

export const SignInDetailsPage = () => (
  <Page
    title={t("Sign in details")}
    text={t(
      "The account to use in each app. Share this computer's address with the people who should watch, and send them to Jellyfin first.",
    )}
  >
    <Section>
      <div className="divide-y">
        {appsOf(useService()).map((login) => (
          <LoginRow key={login.app} login={login} />
        ))}
      </div>
    </Section>
  </Page>
);
