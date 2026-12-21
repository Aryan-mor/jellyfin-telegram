import { Row } from "@/components/page";
import { SubtitleLanguageSelect } from "@/components/subtitle-language-select";
import { Button } from "@/components/ui/button";
import { Separator } from "@/components/ui/separator";
import { Switch } from "@/components/ui/switch";
import { handle } from "@/lib/format";
import { t } from "@/lib/i18n";
import { isJellyfinComplete, isMirrorComplete, type Answers } from "./answers";
import { FolderQuestion } from "./folder-question";
import { JellyfinQuestion } from "./jellyfin-question";
import { MirrorQuestion } from "./mirror-question";
import type { Found } from "./schema";
import { Step, StepActions } from "./step";

const FoundNote = ({ found: { title, bots } }: { found: Found }) => (
  <p className="text-sm">
    {t("Channel {{title}}. Bots: {{bots}}.", {
      title,
      bots: bots.length === 0 ? t("none yet") : bots.map(handle).join(", "),
    })}
  </p>
);

interface LibraryStepProps {
  answers: Answers;
  found?: Found;
  onChange: (part: Partial<Answers>) => void;
  onNext: () => void;
}

/** What the library should have, and where it is kept. */
export const LibraryStep = ({ answers, found, onChange, onNext }: LibraryStepProps) => {
  const switches = [
    { name: "group", title: t("Shared library") },
    { name: "telegramSearch", title: t("Telegram search") },
    { name: "seerr", title: "Seerr" },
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
      <Separator />
      <JellyfinQuestion
        value={answers.jellyfin}
        onChange={(jellyfin) => {
          onChange({ jellyfin });
        }}
      />
      <StepActions>
        <Button
          disabled={!isMirrorComplete(answers.mirror) || !isJellyfinComplete(answers.jellyfin)}
          onClick={onNext}
        >
          {t("Continue")}
        </Button>
      </StepActions>
    </Step>
  );
};
