import { CheckGroup } from "@/components/check-option";
import { MIRROR_KINDS, type MirrorKind } from "@/features/service/schema";
import { t } from "@/lib/i18n";

interface KindPicksProps {
  value: MirrorKind[];
  onChange: (kinds: MirrorKind[]) => void;
  disabled?: boolean;
}

/** Which parts of the library a mirror gets. */
export const KindPicks = ({ value, onChange, disabled }: KindPicksProps) => {
  const names = {
    movie: t("Films"),
    series: t("Series"),
    music: t("Music"),
    video: t("General video"),
  };
  return (
    <CheckGroup
      options={MIRROR_KINDS.map((id) => ({ id, label: names[id] }))}
      value={value}
      onChange={onChange}
      disabled={disabled}
    />
  );
};
