import { CopyField } from "@/components/copy-field";
import { Page, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { AppLink } from "@/components/web-link";
import { appsOf } from "@/features/overview/apps";
import type { ServiceState } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";

const LoginRow = ({ login }: { login: ServiceState["accounts"][number] }) => (
  <TableRow>
    <TableCell>
      <AppLink path={login.path}>{login.app}</AppLink>
      <div className="text-xs text-muted-foreground">{login.note}</div>
    </TableCell>
    {login.user === "" ? (
      <TableCell colSpan={2}>
        <StatusBadge>{t("your own account")}</StatusBadge>
      </TableCell>
    ) : (
      <>
        <TableCell>
          <CopyField value={login.user} />
        </TableCell>
        <TableCell>
          <CopyField value={login.password} />
        </TableCell>
      </>
    )}
  </TableRow>
);

export const SignInDetailsPage = () => (
  <Page
    title={t("Sign in details")}
    text={t(
      "The account to use in each app. Share this computer's address with the people who should watch, and send them to Jellyfin first.",
    )}
  >
    <Section>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t("App")}</TableHead>
            <TableHead>{t("User")}</TableHead>
            <TableHead>{t("Password")}</TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {appsOf(useService()).map((login) => (
            <LoginRow key={login.app} login={login} />
          ))}
        </TableBody>
      </Table>
    </Section>
  </Page>
);
