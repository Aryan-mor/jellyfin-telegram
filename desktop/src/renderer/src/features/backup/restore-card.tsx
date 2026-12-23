import { useRef, useState } from "react";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { Field, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/hooks/use-action";
import { isolated, t } from "@/lib/i18n";
import { write } from "@/lib/service";

const EXTENSION = ".kinobak";
const CHUNK = 0x80_00;

/** The service takes the file as base64 text. Chunks, because a call has a limit of arguments. */
const base64Of = async (file: File) => {
  const bytes = new Uint8Array(await file.arrayBuffer());
  let binary = "";
  for (let at = 0; at < bytes.length; at += CHUNK) {
    binary += String.fromCodePoint(...bytes.subarray(at, at + CHUNK));
  }
  return btoa(binary);
};

/** Brings a backup file back. */
export const RestoreCard = () => {
  const { busy, start } = useAction<"restore">();
  const input = useRef<HTMLInputElement>(null);
  const [file, setFile] = useState<File | null>(null);
  const restore = async () => {
    if (!file) {
      return;
    }
    const agreed = await confirm({
      title: t("Restore this backup?"),
      text: t(
        "The users, passwords and watched marks of now are replaced by those in the file. The present database is kept beside it.",
      ),
      button: t("Restore"),
      danger: true,
    });
    if (!agreed) {
      return;
    }
    await write("/panel/backup/restore", { file: await base64Of(file) });
    setFile(null);
    if (input.current) {
      input.current.value = "";
    }
    toast(t("The backup is ready. Restart to use it."));
  };
  return (
    <Section
      title={t("Restore a backup")}
      text={t(
        "Download the newest file that ends in {{extension}} from your library channel, then choose it here. Sign in with the Telegram account that made it, and Kino finds the key by itself.",
        { extension: isolated(EXTENSION) },
      )}
    >
      <Field label={t("Backup file")}>
        <Input
          ref={input}
          type="file"
          accept={EXTENSION}
          onChange={(event) => {
            setFile(event.target.files?.[0] ?? null);
          }}
        />
      </Field>
      <Button
        variant="outline"
        disabled={file === null}
        loading={busy !== null}
        onClick={() => {
          start("restore", restore);
        }}
      >
        {t("Restore")}
      </Button>
    </Section>
  );
};
