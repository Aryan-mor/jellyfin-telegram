import { Link } from "react-router";
import { Notice } from "@/components/notice";
import { Button } from "@/components/ui/button";
import { t } from "@/lib/i18n";

/** Sends the person to the accounts, for a tool that needs one. */
export const SignInFirst = () => (
  <Notice
    tone="warn"
    action={
      <Button size="sm" variant="outline" asChild>
        <Link to="/accounts">{t("Accounts")}</Link>
      </Button>
    }
  >
    {t("No Telegram account is signed in. Sign one in first.")}
  </Notice>
);
