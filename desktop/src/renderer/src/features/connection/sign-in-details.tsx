import { CopyField } from "@/components/copy-field";
import { Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { AppLink } from "@/components/web-link";
import type { ServiceState } from "@/features/service/schema";
import { t } from "@/lib/i18n";

type Login = ServiceState["accounts"][number];

const LoginRow = ({ login: { app, path, note, user, password } }: { login: Login }) => (
  <div className="grid gap-3 py-3 md:grid-cols-[minmax(0,1fr)_11rem_13rem] md:items-start">
    <div className="min-w-0">
      <AppLink path={path}>{app}</AppLink>
      <div className="text-xs wrap-break-word text-muted-foreground">{note}</div>
    </div>
    {user === "" ? (
      <div className="md:col-span-2">
        <StatusBadge>{t("your own account")}</StatusBadge>
      </div>
    ) : (
      <>
        <CopyField label={t("User")} value={user} />
        <CopyField label={t("Password")} value={password} />
      </>
    )}
  </div>
);

/** The account that players sign in with. */
export const SignInDetails = ({ logins }: { logins: Login[] }) => (
  <Section
    title={t("Sign in details")}
    text={t("The account to use in every player and in the web player.")}
  >
    <div className="divide-y">
      {logins.map((login) => (
        <LoginRow key={login.app} login={login} />
      ))}
    </div>
  </Section>
);
