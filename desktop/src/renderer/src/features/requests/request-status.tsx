import { StatusBadge, type Tone } from "@/components/status-badge";
import { t } from "@/lib/i18n";
import type { RequestStatus } from "./schema";

const TONES: Record<RequestStatus, Tone> = {
  waiting: "warn",
  pending: "info",
  searching: "warn",
  available: "ok",
  failed: "bad",
  declined: "bad",
};

export const statusNames = (): Record<RequestStatus, string> => ({
  waiting: t("Waiting for approval"),
  pending: t("Pending"),
  searching: t("Searching"),
  available: t("Available"),
  failed: t("Failed"),
  declined: t("Declined"),
});

export const RequestStatusBadge = ({ status }: { status: RequestStatus }) => (
  <StatusBadge tone={TONES[status]}>{statusNames()[status]}</StatusBadge>
);
