import { Copy, KeyRound } from "lucide-react";
import { Link } from "react-router";
import { toast } from "sonner";
import { CopyField } from "@/components/copy-field";
import { Notice } from "@/components/notice";
import { EmptyNote, Section } from "@/components/page";
import { PasswordField } from "@/components/password-field";
import { Button } from "@/components/ui/button";
import type { BuiltInInfo } from "@/features/service/kino-info";
import { ChangePassword } from "@/features/users/change-password";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { AddressBadge } from "./address-badge";
import { addressKind, sortAddresses } from "./address-kind";

const players = () => [
  {
    name: "Fladder",
    devices: t("Android, iOS, Windows, macOS, Linux and web"),
    text: t(
      "Add a server, paste the Kino address and sign in. For requests, enter the same address as the Seerr address.",
    ),
  },
  {
    name: "Swiftfin",
    devices: t("iPhone, iPad and Apple TV"),
    text: t("Choose Connect to Server, enter the Kino address and sign in."),
  },
  {
    name: "Findroid",
    devices: t("Android phones and tablets"),
    text: t("Add a server, enter the Kino address and sign in."),
  },
  {
    name: "Infuse",
    devices: t("iPhone, iPad, Apple TV and Mac"),
    text: t(
      "Add a media server, choose Jellyfin as its type, then enter the Kino address and sign in.",
    ),
  },
];

const ROW = "flex items-center gap-3 rounded-lg border border-border/60 bg-muted/30 px-3.5 py-2.5";

const copyUrl = async (value: string) => {
  try {
    await navigator.clipboard.writeText(value);
    toast(t("Copied"));
  } catch (error) {
    toast.error(messageOf(error));
  }
};

const AddressRow = ({ url }: { url: string }) => (
  <li className={ROW}>
    <div className="min-w-0 flex-1 space-y-1">
      <div className="flex min-w-0 items-center gap-2">
        <AddressBadge url={url} />
        <span className="truncate text-xs text-muted-foreground">
          {addressKind(url) === "this-pc"
            ? t("Only on the computer that runs Kino")
            : t("For phones, TVs and other computers")}
        </span>
      </div>
      <code dir="ltr" className="block truncate text-sm">
        {url}
      </code>
    </div>
    <Button
      size="sm"
      variant="outline"
      className="shrink-0"
      onClick={() => {
        void copyUrl(url);
      }}
    >
      <Copy />
      {t("Copy")}
    </Button>
  </li>
);

const Addresses = ({ localUrl, lanUrls }: Pick<BuiltInInfo, "localUrl" | "lanUrls">) => {
  const urls = sortAddresses([...lanUrls, localUrl]);
  if (urls.length === 0) {
    return <EmptyNote>{t("No network address yet.")}</EmptyNote>;
  }
  return (
    <ul className="space-y-2">
      {urls.map((url) => (
        <AddressRow key={url} url={url} />
      ))}
    </ul>
  );
};

const Login = ({
  adminId,
  adminUsername,
  adminPassword,
}: Pick<BuiltInInfo, "adminId" | "adminUsername" | "adminPassword">) => (
  <div className="space-y-2">
    <div className={ROW}>
      <div className="min-w-0 flex-1">
        <CopyField label={t("Admin user")} value={adminUsername} />
      </div>
    </div>
    <div className={ROW}>
      <div className="min-w-0 flex-1 space-y-2">
        {adminPassword === "" ? (
          <p className="text-sm text-muted-foreground">
            {t("The file with the first password was removed. Use the password you noted.")}
          </p>
        ) : (
          <PasswordField label={t("Password")} value={adminPassword} />
        )}
        {adminId !== "" && (
          <ChangePassword
            id={adminId}
            name={adminUsername}
            trigger={
              <Button size="sm" variant="outline">
                <KeyRound />
                {t("Change password")}
              </Button>
            }
          />
        )}
      </div>
    </div>
  </div>
);

/** Everything a player needs to know about this server. */
export const ConnectCard = ({ info }: { info: BuiltInInfo }) => (
  <Section
    title={t("Connect to Kino")}
    text={t("Copy an address into your player, then sign in with the admin user.")}
    actions={
      <Button size="sm" variant="outline" asChild>
        <Link to="/settings/connection">{t("Sign in details")}</Link>
      </Button>
    }
  >
    <div className="grid gap-6 md:grid-cols-2">
      <Addresses {...info} />
      <Login {...info} />
    </div>
    <Notice>
      {t(
        "In Fladder and Streamyfin the same Kino address works twice: as the media server, and as the Seerr address for requests. Nothing else has to be installed.",
      )}
    </Notice>
    <ul className="grid gap-3 sm:grid-cols-2 lg:grid-cols-4">
      {players().map(({ name, devices, text }) => (
        <li key={name} className="rounded-lg border bg-background p-3">
          <h3 className="text-sm font-semibold">{name}</h3>
          <p className="text-xs text-muted-foreground">{devices}</p>
          <p className="mt-2 text-sm">{text}</p>
        </li>
      ))}
    </ul>
  </Section>
);
