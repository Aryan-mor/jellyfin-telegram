import { BigChoice } from "@/components/big-choice";
import { ErrorNote, Field, Row } from "@/components/page";
import { Input } from "@/components/ui/input";
import { Switch } from "@/components/ui/switch";
import { cleanUsername, isUsernameAllowed } from "@/features/mirrors/username";
import { t } from "@/lib/i18n";
import type { MirrorAnswer } from "./answers";

interface MirrorQuestionProps {
  value: MirrorAnswer;
  onChange: (mirror: MirrorAnswer) => void;
}

/** Whether a public channel gets a copy of the library, and which one. */
export const MirrorQuestion = ({ value, onChange }: MirrorQuestionProps) => {
  const change = (part: Partial<MirrorAnswer>) => {
    onChange({ ...value, ...part });
  };
  const badName = !isUsernameAllowed(cleanUsername(value.username));
  return (
    <>
      <Row
        title={t("Public mirror")}
        text={t("A second public channel gets a copy of films and series. On by default.")}
      >
        <Switch
          aria-label={t("Public mirror")}
          checked={value.kind !== "none"}
          onCheckedChange={(on) => {
            change({ kind: on ? "new" : "none" });
          }}
        />
      </Row>
      {value.kind !== "none" && (
        <div className="space-y-2">
          <BigChoice
            title={t("Create automatically")}
            text={t("A name and a username are already chosen. Change them if you want.")}
            selected={value.kind === "new"}
            onSelect={() => {
              change({ kind: "new" });
            }}
          >
            <Field label={t("Name")}>
              <Input
                value={value.title}
                onChange={(event) => {
                  change({ title: event.target.value });
                }}
              />
            </Field>
            <Field label={t("Username")}>
              <Input
                dir="ltr"
                aria-invalid={badName}
                value={value.username}
                onChange={(event) => {
                  change({ username: event.target.value });
                }}
              />
            </Field>
            {badName && (
              <ErrorNote>
                {t("Use 5 to 32 letters, digits or _, starting with a letter.")}
              </ErrorNote>
            )}
          </BigChoice>
          <BigChoice
            title={t("I already have a public channel")}
            text={t("Paste a message link or @username. The bot is added as admin.")}
            selected={value.kind === "existing"}
            onSelect={() => {
              change({ kind: "existing" });
            }}
          >
            <Input
              dir="ltr"
              aria-label={t("Channel link")}
              value={value.channel}
              placeholder="@films"
              onChange={(event) => {
                change({ channel: event.target.value });
              }}
            />
          </BigChoice>
        </div>
      )}
    </>
  );
};
