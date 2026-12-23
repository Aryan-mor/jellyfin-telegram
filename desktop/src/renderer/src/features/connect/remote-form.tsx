import { remoteServerSchema, type Connection } from "@shared/connection";
import { useState } from "react";
import { ErrorNote, Field } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { useSetConnection } from "./queries";

const failure = (kind: Connection["kind"]) => {
  if (kind === "running" || kind === "setup") {
    return "";
  }
  return kind === "denied"
    ? t("The service does not accept this code.")
    : t("No service answers at this address.");
};

/** Connects to a service on another computer. */
export const RemoteForm = () => {
  const setConnection = useSetConnection();
  const { busy, start } = useAction<"connect">();
  const [address, setAddress] = useState("");
  const [code, setCode] = useState("");
  const [problem, setProblem] = useState("");
  const server = remoteServerSchema.safeParse({ address, code });

  const connect = () => {
    if (!server.success) {
      return;
    }
    start("connect", async () => {
      const connection = await window.desktop.useRemote(server.data);
      const found = failure(connection.kind);
      setProblem(found);
      if (found === "") {
        await setConnection(connection);
      }
    });
  };

  return (
    <form
      className="space-y-3"
      onSubmit={(event) => {
        event.preventDefault();
        connect();
      }}
    >
      <p className="text-sm text-muted-foreground">
        {t(
          "On the computer where the service runs, open this app, then Settings, Addresses. It shows the address and copies the code.",
        )}
      </p>
      <Field label={t("Address")}>
        <Input
          dir="ltr"
          value={address}
          placeholder="192.168.1.4:8099"
          onChange={(event) => {
            setAddress(event.target.value);
          }}
        />
      </Field>
      <Field label={t("Code")}>
        <Input
          dir="ltr"
          type="password"
          autoComplete="off"
          value={code}
          onChange={(event) => {
            setCode(event.target.value);
          }}
        />
      </Field>
      {problem !== "" && <ErrorNote>{problem}</ErrorNote>}
      <Button type="submit" className="w-full" disabled={!server.success} loading={busy !== null}>
        {t("Connect")}
      </Button>
    </form>
  );
};
