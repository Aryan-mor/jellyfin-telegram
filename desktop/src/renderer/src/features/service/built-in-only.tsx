import type { ReactNode } from "react";
import { Notice } from "@/components/notice";
import { ErrorNote } from "@/components/page";
import { messageOf } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { useKinoInfo, type BuiltInInfo } from "./kino-info";

/** Shows its content only when this service runs the media server of Kino. */
export const BuiltInOnly = ({ children }: { children: (info: BuiltInInfo) => ReactNode }) => {
  const { data, error } = useKinoInfo();
  if (!data) {
    return error && <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data.standalone) {
    return (
      <Notice>
        {t("This service was set up with another media server. This screen needs the one in Kino.")}
      </Notice>
    );
  }
  return children(data);
};
