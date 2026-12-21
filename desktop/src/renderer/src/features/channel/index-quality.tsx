import { CheckGroup, CheckOption } from "@/components/check-option";
import { Section } from "@/components/page";
import { useRefreshState } from "@/features/service/queries";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

const SIZES = [
  { id: "480", label: "480" },
  { id: "720", label: "720" },
  { id: "1080", label: "1080" },
  { id: "2k", label: "2K" },
  { id: "4k", label: "4K" },
];

/** Which picture sizes the library keeps. An empty list keeps all of them. */
export const IndexQuality = ({ picked }: { picked: string[] }) => {
  const refresh = useRefreshState();
  const { busy, start } = useAction<"save">();
  const save = (qualities: string[]) => {
    start("save", async () => {
      await write("/panel/index-quality", {
        qualities: qualities.length === SIZES.length ? [] : qualities,
      });
      await refresh();
    });
  };
  return (
    <Section
      title={t("Index quality")}
      text={t(
        "Pick which picture sizes are indexed. All keeps every file. A picked list leaves other sizes out of the library, out of subtitle extraction, out of mirrors, and out of copies from other channels. They return if you widen the list. A file with no size in the name is measured, and kept only when that size is picked. Music stays.",
      )}
    >
      <div className="flex flex-wrap gap-x-4 gap-y-2">
        <CheckOption
          label={t("All")}
          disabled={busy !== null}
          checked={picked.length === 0}
          onChange={(all) => {
            if (all) {
              save([]);
            }
          }}
        />
        <CheckGroup options={SIZES} value={picked} disabled={busy !== null} onChange={save} />
      </div>
    </Section>
  );
};
