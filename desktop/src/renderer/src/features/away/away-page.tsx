import { toast } from "sonner";
import { CopyField } from "@/components/copy-field";
import { EmptyNote, Page, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";

const OtherComputerCard = () => {
  const { busy, start } = useAction<"copy">();
  return (
    <Section
      title={t("Use this app on another computer")}
      text={t(
        "Install the app there, choose Connect to another computer, and enter one of the addresses above and this code. The code opens every setting, so only give it to someone you trust.",
      )}
    >
      <Button
        variant="outline"
        loading={busy !== null}
        onClick={() => {
          start("copy", async () => {
            await window.desktop.copyCode();
            toast(t("Copied"));
          });
        }}
      >
        {t("Copy the code")}
      </Button>
    </Section>
  );
};

export const AwayPage = () => {
  const { addresses } = useService();
  return (
    <Page
      title={t("Away from home")}
      text={t(
        "At home, open an address tagged At home. Away from home, use Tailscale. It is a private network between your own devices. Nothing is published on the public internet.",
      )}
    >
      <Section title={t("Addresses")}>
        <ul className="divide-y">
          {addresses.map(({ url, away }) => (
            <li key={url} className="flex items-center gap-4 py-2">
              <div className="w-32 shrink-0">
                <StatusBadge tone={away ? "info" : "ok"}>
                  {away ? t("Away from home") : t("At home")}
                </StatusBadge>
              </div>
              <div className="min-w-0 flex-1">
                <CopyField value={url} />
              </div>
            </li>
          ))}
        </ul>
        {addresses.length === 0 && <EmptyNote>{t("No network address yet.")}</EmptyNote>}
      </Section>
      <Section title={t("Set up Tailscale")}>
        <ol className="list-decimal space-y-1 ps-5 text-sm">
          <li>{t("Install Tailscale on this computer.")}</li>
          <li>{t("Install it on the phone or the TV.")}</li>
          <li>{t("Sign both devices in to the same Tailscale account.")}</li>
          <li>{t("Open the address tagged Away from home.")}</li>
          <li>
            {t(
              "Do not turn on Tailscale Funnel. Funnel would publish Jellyfin to the whole internet, and it is a poor fit for video. No router port has to be opened.",
            )}
          </li>
        </ol>
      </Section>
      <OtherComputerCard />
    </Page>
  );
};
