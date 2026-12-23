import { useState } from "react";
import { EmptyNote, Page, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { useRefreshState } from "@/features/service/queries";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { AccountRow } from "./account-row";
import { LoginForm } from "./login-form";

const LOGIN = "/panel/accounts/login";

const AddAccount = () => {
  const refresh = useRefreshState();
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        size="sm"
        onClick={() => {
          setOpen(true);
        }}
      >
        {t("Add account")}
      </Button>
      <Dialog
        open={open}
        onOpenChange={(isOpen) => {
          setOpen(isOpen);
          if (!isOpen) {
            // The service also drops a login nobody finishes.
            write(LOGIN, { cancel: true }).catch(() => undefined);
          }
        }}
      >
        <DialogContent aria-describedby={undefined}>
          <DialogHeader>
            <DialogTitle>{t("Add account")}</DialogTitle>
          </DialogHeader>
          <LoginForm
            path={LOGIN}
            onDone={() => {
              setOpen(false);
              void refresh();
            }}
          />
        </DialogContent>
      </Dialog>
    </>
  );
};

export const AccountsPage = () => {
  const { telegram } = useService();
  return (
    <Page
      title={t("Telegram account")}
      text={t(
        "Sign in first. Channels and the other tools open once an account is signed in. The account must be an admin of the library channel with permission to post.",
      )}
    >
      <Section title={t("Accounts")} actions={<AddAccount />}>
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
