import { Check, Trash2, X } from "lucide-react";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { Button } from "@/components/ui/button";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { useAction } from "@/hooks/use-action";
import { day, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { remove, write } from "@/lib/service";
import { useRefreshRequests } from "./queries";
import { RequestStatusBadge } from "./request-status";
import type { MediaRequest } from "./schema";
import { kindAndYear, Poster, TmdbActions } from "./title";

const DeleteButton = ({ id, title }: Pick<MediaRequest, "id" | "title">) => {
  const refresh = useRefreshRequests();
  const { busy, start } = useAction<"delete">();
  const deleteRequest = async () => {
    const agreed = await confirm({
      title: t("Delete this request?"),
      text: t("{{title}} is no longer searched. Files in the library stay.", { title }),
      button: t("Delete"),
      danger: true,
    });
    if (agreed) {
      await remove(`/panel/requests/${id}`);
      toast(t("Request deleted"));
      await refresh();
    }
  };
  return (
    <Button
      size="icon"
      variant="ghost"
      aria-label={t("Delete the request for {{title}}", { title })}
      loading={busy !== null}
      onClick={() => {
        start("delete", deleteRequest);
      }}
    >
      {busy === null && <Trash2 />}
    </Button>
  );
};

/** Approves a request that waits or was declined, and declines one that waits. */
const DecisionButtons = ({ id, title, status }: Pick<MediaRequest, "id" | "title" | "status">) => {
  const refresh = useRefreshRequests();
  const { busy, start } = useAction<"approve" | "decline">();
  const decide = (verb: "approve" | "decline") => {
    start(verb, async () => {
      await write(`/panel/requests/${id}/${verb}`);
      await refresh();
    });
  };
  if (status !== "waiting" && status !== "declined") {
    return null;
  }
  return (
    <>
      <Button
        size="icon"
        variant="ghost"
        aria-label={t("Approve the request for {{title}}", { title })}
        loading={busy === "approve"}
        disabled={busy !== null}
        onClick={() => {
          decide("approve");
        }}
      >
        {busy !== "approve" && <Check />}
      </Button>
      {status === "waiting" && (
        <Button
          size="icon"
          variant="ghost"
          aria-label={t("Decline the request for {{title}}", { title })}
          loading={busy === "decline"}
          disabled={busy !== null}
          onClick={() => {
            decide("decline");
          }}
        >
          {busy !== "decline" && <X />}
        </Button>
      )}
    </>
  );
};

const Row = ({ request }: { request: MediaRequest }) => {
  const { id, title, mediaType, tmdbId, posterPath, seasons, status, statusMessage } = request;
  return (
    <TableRow>
      <TableCell>
        <div className="flex items-center gap-3">
          <Poster mediaType={mediaType} posterPath={posterPath} className="w-10" />
          <div className="min-w-0 whitespace-normal">
            <div className="flex items-center gap-1">
              <span className="font-medium">{title}</span>
              <TmdbActions mediaType={mediaType} tmdbId={tmdbId} title={title} />
            </div>
            <div className="text-xs text-muted-foreground">
              {joined([
                kindAndYear(request),
                seasons.length > 0 ? t("Seasons {{list}}", { list: seasons.join(", ") }) : "",
              ])}
            </div>
          </div>
        </div>
      </TableCell>
      <TableCell className="whitespace-normal">
        <RequestStatusBadge status={status} />
        {statusMessage !== "" && (
          <div className="mt-1 max-w-64 text-xs text-muted-foreground">{statusMessage}</div>
        )}
      </TableCell>
      <TableCell>{request.requestedBy === "" ? "–" : request.requestedBy}</TableCell>
      <TableCell>{day(request.createdAt)}</TableCell>
      <TableCell className="text-end">
        <DecisionButtons id={id} title={title} status={status} />
        <DeleteButton id={id} title={title} />
      </TableCell>
    </TableRow>
  );
};

export const RequestTable = ({ requests }: { requests: MediaRequest[] }) => (
  <Table>
    <TableHeader>
      <TableRow>
        <TableHead>{t("Title")}</TableHead>
        <TableHead>{t("Status")}</TableHead>
        <TableHead>{t("Requested by")}</TableHead>
        <TableHead>{t("Date")}</TableHead>
        <TableHead>
          <span className="sr-only">{t("Delete")}</span>
        </TableHead>
      </TableRow>
    </TableHeader>
    <TableBody>
      {requests.map((request) => (
        <Row key={request.id} request={request} />
      ))}
    </TableBody>
  </Table>
);
