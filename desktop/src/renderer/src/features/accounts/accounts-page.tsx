import { EmptyNote, Page, Section } from "@/components/page";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { AccountRow } from "./account-row";
import { AddAccount } from "./add-account";

export const AccountsPage = () => {
  const { telegram } = useService();
  return (
    <Page
      title={t("Telegram account")}
      text={t(
        "Sign in first. Channels and the other tools open once an account is signed in. The account must be an admin of the library channel with permission to post.",
      )}
    >
      <Section
        title={t("Accounts")}
        actions={<AddAccount label={t("Add account")} path="/panel/accounts/login" />}
      >
        <ul className="divide-y">
          {telegram.map((account) => (
            <AccountRow key={account.userId} account={account} />
          ))}
        </ul>
        {telegram.length === 0 && <EmptyNote>{t("No Telegram account is signed in.")}</EmptyNote>}
      </Section>
      <p className="text-sm text-muted-foreground">
        {t(
          "A file larger than the account can send is refused, not split. Sign-in works from this computer or over Tailscale only. The session is stored in data/users and is not encrypted, so keep that folder like a password.",
        )}
      </p>
    </Page>
  );
};
