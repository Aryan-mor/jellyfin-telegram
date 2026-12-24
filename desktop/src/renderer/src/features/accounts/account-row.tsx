import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { Progress } from "@/components/progress";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { accountName } from "@/features/service/names";
import { useRefreshState } from "@/features/service/queries";
import type { TelegramAccount } from "@/features/service/schema";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { fileSize } from "@/lib/format";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

const Upload = ({ done, total }: { done: number; total: number }) => {
  const label = t("Uploading {{done}} of {{total}}", {
    done: fileSize(done),
    total: fileSize(total),
  });
  return (
    <div className="max-w-sm space-y-1">
      <Progress percent={(done / total) * 100} label={label} />
      <p className="text-xs text-muted-foreground">{label}</p>
    </div>
  );
};

export const AccountRow = ({ account }: { account: TelegramAccount }) => {
  const refresh = useRefreshState();
  const { telegram } = useService();
  const { busy, start } = useAction<"sign-out">();
  const name = accountName(account);

  const signOut = async () => {
    const agreed = await confirm({
      title: t("Sign out {{name}}?", { name }),
      text:
        telegram.length > 1
          ? t(
              "If you are moving to another account, first switch to it under Shared library, Advanced. The account that owns the channel has to add the new bots, so it must still be signed in then.",
            )
          : t(
              "The session on this computer is ended. Tools that need an account stop until one is signed in again.",
            ),
      button: t("Sign out"),
      danger: true,
    });
    if (agreed) {
      await write("/panel/accounts/logout", { userId: account.userId });
      toast(t("Signed out"));
      await refresh();
    }
  };

  return (
    <li className="flex items-start justify-between gap-4 py-3">
      <div className="min-w-0 space-y-1.5">
        <div className="font-medium">{name}</div>
        <div className="flex flex-wrap items-center gap-1">
          <StatusBadge tone={account.connected ? "ok" : "warn"}>
            {account.connected ? t("connected") : t("not connected")}
          </StatusBadge>
          <StatusBadge tone={account.admin ? "ok" : "bad"}>
            {account.admin ? t("admin") : t("not an admin")}
          </StatusBadge>
          <StatusBadge>{account.premium ? t("Premium") : t("Standard")}</StatusBadge>
          {account.maxBytes > 0 && (
            <span className="text-xs text-muted-foreground">
              {t("{{cap}} MB limit", { cap: Math.round(account.maxBytes / 1e6) })}
            </span>
          )}
          {account.error !== "" && <StatusBadge tone="bad">{account.error}</StatusBadge>}
        </div>
        {account.busy && account.total > 0 && (
          <Upload done={account.progress} total={account.total} />
        )}
      </div>
      <Button
        size="sm"
        variant="ghost"
        loading={busy !== null}
        onClick={() => {
          start("sign-out", signOut);
        }}
      >
        {t("Sign out")}
      </Button>
    </li>
  );
};
