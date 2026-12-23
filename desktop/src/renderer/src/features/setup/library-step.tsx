import { useState } from "react";
import { Notice } from "@/components/notice";
import { Row } from "@/components/page";
import { SubtitleLanguageSelect } from "@/components/subtitle-language-select";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { handle } from "@/lib/format";
import { t } from "@/lib/i18n";
import { isMirrorComplete, type Answers } from "./answers";
import { FolderQuestion } from "./folder-question";
import { MirrorQuestion } from "./mirror-question";
import type { Found } from "./schema";
import { Step, StepActions } from "./step";

const FoundNote = ({ found: { title, bots, waiting } }: { found: Found }) => (
  <>
    <p className="text-sm">
      {t("Channel {{title}}. Bots: {{bots}}.", {
        title,
        bots: bots.length === 0 ? t("none yet") : bots.map(handle).join(", "),
      })}
    </p>
    {waiting.length > 0 && (
      <Notice tone="warn">
        {t(
          "Telegram does not let a new admin add bots yet. Before you continue, ask the owner of the channel to add these in their Kino, under Shared library, Advanced: {{bots}}",
          { bots: waiting.map(handle).join(", ") },
        )}
      </Notice>
    )}
  </>
);

interface LibraryStepProps {
  answers: Answers;
  found?: Found;
  onChange: (part: Partial<Answers>) => void;
  onNext: () => void;
}

/** What the library should have, and where it is kept. */
export const LibraryStep = ({ answers, found, onChange, onNext }: LibraryStepProps) => {
  const [areBotsAdded, setAreBotsAdded] = useState(false);
  const needsBots = found !== undefined && found.waiting.length > 0;
  const switches = [
    { name: "group", title: t("Shared library") },
    { name: "telegramSearch", title: t("Telegram search") },
  ] as const;
  return (
    <Step
      title={t("Subtitles")}
      text={t("Pick every language to keep. The first one is preferred.")}
    >
      <SubtitleLanguageSelect
        value={answers.languages}
        onChange={(languages) => {
          onChange({ languages });
        }}
      />
      {found && <FoundNote found={found} />}
      {needsBots && (
        <Row title={t("The owner added these bots")}>
          <Switch
            aria-label={t("The owner added these bots")}
            checked={areBotsAdded}
            onCheckedChange={setAreBotsAdded}
          />
        </Row>
      )}
      <Separator />
      <MirrorQuestion
        value={answers.mirror}
        onChange={(mirror) => {
          onChange({ mirror });
        }}
      />
      <Separator />
      {switches.map(({ name, title }) => (
        <Row key={name} title={title}>
          <Switch
            aria-label={title}
            checked={answers[name]}
            onCheckedChange={(on) => {
              onChange({ [name]: on });
            }}
          />
        </Row>
      ))}
      <Separator />
      <FolderQuestion
        value={answers.folder}
        onChange={(folder) => {
          onChange({ folder });
        }}
      />
      <StepActions>
        <Button
          disabled={!isMirrorComplete(answers.mirror) || (needsBots && !areBotsAdded)}
          onClick={onNext}
        >
          {t("Continue")}
        </Button>
      </StepActions>
    </Step>
  );
};
