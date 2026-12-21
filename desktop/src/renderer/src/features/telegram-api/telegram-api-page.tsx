import { useState } from "react";
import { toast } from "sonner";
import { Field, Page, Row, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useRefreshState } from "@/features/service/queries";
import { useService } from "@/features/service/use-service";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { ApiKeyHelp } from "./api-key-help";

const ApiForm = ({ onCancel }: { onCancel?: () => void }) => {
  const { apiId, defaultApi } = useService();
  const refresh = useRefreshState();
  const { busy, start } = useAction<"save">();
  const [id, setId] = useState("");
  const [hash, setHash] = useState("");

  const save = async () => {
    await write("/panel/settings", { apiId: id.trim(), apiHash: hash.trim() });
    setId("");
    setHash("");
    toast(t("Saved. Restart to use it."));
    await refresh();
  };

  return (
    <>
      <ApiKeyHelp />
      <div className="grid gap-3 sm:grid-cols-2">
        <Field label={t("API ID")}>
          <Input
            dir="ltr"
            inputMode="numeric"
            value={id}
            placeholder={apiId === 0 ? "api_id" : String(apiId)}
            onChange={(event) => {
              setId(event.target.value);
            }}
          />
        </Field>
        <Field label={t("API hash")}>
          <Input
            dir="ltr"
            type="password"
            autoComplete="off"
            value={hash}
            placeholder={defaultApi ? "api_hash" : t("Leave empty to keep the saved hash")}
            onChange={(event) => {
              setHash(event.target.value);
            }}
          />
        </Field>
      </div>
      <div className="flex justify-end gap-2">
        {onCancel && (
          <Button size="sm" variant="ghost" onClick={onCancel}>
            {t("Cancel")}
          </Button>
        )}
        <Button
          size="sm"
          disabled={id.trim() === "" && hash.trim() === ""}
          loading={busy !== null}
          onClick={() => {
            start("save", save);
          }}
        >
          {t("Save")}
        </Button>
      </div>
    </>
  );
};

export const TelegramApiPage = () => {
  const { defaultApi } = useService();
  const [replacing, setReplacing] = useState(false);
  return (
    <Page
      title={t("Telegram API")}
      text={t(
        "The API ID and API hash identify this program to Telegram. They are not the bot token.",
      )}
    >
      <Section>
        {defaultApi && !replacing ? (
          <Row
            title={t("Default")}
            text={t("You're using the default. Replace it here if you want your own.")}
          >
            <Button
              size="sm"
              variant="outline"
              onClick={() => {
                setReplacing(true);
              }}
            >
              {t("Replace")}
            </Button>
          </Row>
        ) : (
          <ApiForm
            onCancel={
              defaultApi
                ? () => {
                    setReplacing(false);
                  }
                : undefined
            }
          />
        )}
      </Section>
    </Page>
  );
};
