import { Disclosure } from "@/components/disclosure";
import { WebLink } from "@/components/web-link";
import { t } from "@/lib/i18n";

/** Explains where a person gets an own API ID and API hash. */
export const ApiKeyHelp = () => (
  <Disclosure title={t("Where do I get these?")}>
    <p>
      {t(
        "Telegram does not offer a public ID you can download or copy from someone else. Each person creates a pair, free, with their own phone number. This program speaks Telegram's own protocol, and that protocol refuses a connection without this pair.",
      )}
    </p>
    <p>
      {t(
        "Open my.telegram.org, then API development tools, and copy the numeric App api_id and the App api_hash.",
      )}{" "}
      <WebLink url="https://my.telegram.org">my.telegram.org</WebLink>
    </p>
  </Disclosure>
);
