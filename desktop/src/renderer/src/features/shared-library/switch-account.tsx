import { useState } from "react";
import { toast } from "sonner";
import { Row, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { AddAccount } from "@/features/accounts/add-account";
import { accountName } from "@/features/service/names";
import { useJob } from "@/features/service/queries";
import { useService } from "@/features/service/use-service";
import { t } from "@/lib/i18n";
import { accountState } from "./account-state";
import { SwitchDialog } from "./switch-dialog";

/** Moves this installation to another Telegram account, with bots of its own. */
export const SwitchAccount = () => {
  const { telegram } = useService();
  const { data: job } = useJob();
  const [movingTo, setMovingTo] = useState<number | null>(null);
  const target = telegram.find(({ userId }) => userId === movingTo);

  return (
    <Section
      title={t("Switch this Kino to another account")}
      text={t(
        "The channel, the library, the users and the watched state stay. Only the bots are made again. Do not sign out first: the present account lets the new one in and makes its bots admins. It stays the owner of the channel.",
      )}
      actions={
        <AddAccount
          label={t("Sign in the other account")}
          path="/panel/share/login"
          onSignedIn={({ userId, owner }) => {
            // The owner mostly comes back to let another account take over.
            if (owner) {
              toast.success(
                t(
                  "The owner of the channel is signed in. Now press Switch to this account beside the account this Kino should use.",
                ),
              );
            } else {
              setMovingTo(userId);
            }
          }}
        />
      }
    >
      {telegram.map((account) => (
        <Row key={account.userId} title={accountName(account)} text={accountState(account)}>
          <Button
            size="sm"
            variant="outline"
            disabled={job?.running === true || !account.connected || !account.admin}
            onClick={() => {
              setMovingTo(account.userId);
            }}
          >
            {t("Switch to this account")}
          </Button>
        </Row>
      ))}
      {target && (
        <SwitchDialog
          account={target}
          onClose={() => {
            setMovingTo(null);
          }}
        />
      )}
    </Section>
  );
};
