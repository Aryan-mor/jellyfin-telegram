import { StatusBadge, type Tone } from "@/components/status-badge";
import { t } from "@/lib/i18n";
import type { RequestStatus } from "./schema";

const TONES: Record<RequestStatus, Tone> = {
  pending: "info",
  searching: "warn",
  available: "ok",
  failed: "bad",
};

export const statusNames = (): Record<RequestStatus, string> => ({
  pending: t("Pending"),
  searching: t("Searching"),
  available: t("Available"),
  failed: t("Failed"),
});

export const RequestStatusBadge = ({ status }: { status: RequestStatus }) => (
  <StatusBadge tone={TONES[status]}>{statusNames()[status]}</StatusBadge>
);
