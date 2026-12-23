import { useState, type SyntheticEvent } from "react";
import { toast } from "sonner";
import { Field, Section } from "@/components/page";
import { SelectField } from "@/components/select-field";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/hooks/use-action";
import { joined } from "@/lib/format";
import { isolated, t } from "@/lib/i18n";
import { ask } from "@/lib/service";
import { useRefreshUsers, useUsers } from "./queries";
import { deviceSchema, type Device } from "./schema";

const CODE_LENGTH = 6;

const digitsOf = (text: string) => text.replaceAll(/\D/g, "").slice(0, CODE_LENGTH);

const nameOf = ({ name, app }: Device) => isolated(joined([name, app]));

interface ApproveProps {
  code: string;
  device: Device;
  onDone: () => void;
}

/** The last look at the device before it is signed in. */
const Approve = ({ code, device, onDone }: ApproveProps) => {
  const users = useUsers().data?.items ?? [];
  const refresh = useRefreshUsers();
  const { busy, start } = useAction<"approve">();
  const [picked, setPicked] = useState("");
  const userId = picked === "" ? (users[0]?.id ?? "") : picked;
  const approve = async () => {
    await ask("/panel/quick-connect/approve", { code, userId }, deviceSchema);
    toast(t("{{device}} is signed in.", { device: nameOf(device) }));
    onDone();
    await refresh();
  };
  return (
    <div className="space-y-3 rounded-lg border bg-muted/30 p-3">
      <p className="text-sm">
        {t("This device wants to sign in: {{device}}. Go on only if it is yours.", {
          device: nameOf(device),
        })}
      </p>
      <div className="flex flex-wrap items-center gap-2">
        <SelectField
          label={t("Sign in as")}
          className="w-48"
          value={userId}
          choices={users.map(({ id, name }) => ({ value: id, label: name }))}
          onChange={setPicked}
        />
        <Button
          disabled={userId === ""}
          loading={busy !== null}
          onClick={() => {
            start("approve", approve);
          }}
        >
          {t("Sign this device in")}
        </Button>
        <Button variant="ghost" onClick={onDone}>
          {t("Cancel")}
        </Button>
      </div>
    </div>
  );
};

/** Signs a TV or phone in with the code it shows, so nobody types a password with a remote. */
export const QuickConnectCard = () => {
  const [code, setCode] = useState("");
  const [device, setDevice] = useState<Device | null>(null);
  const { busy, start } = useAction<"find">();
  const find = async () => {
    setDevice(await ask("/panel/quick-connect/find", { code }, deviceSchema));
  };
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    start("find", find);
  };
  return (
    <Section
      title={t("Sign in with a code")}
      text={t(
        "Choose Quick Connect in the player on your TV or phone, then type the code it shows. No password is needed there.",
      )}
    >
      <form className="flex items-end gap-2" onSubmit={submit}>
        <Field label={t("Quick Connect code")} className="w-40">
          <Input
            dir="ltr"
            inputMode="numeric"
            autoComplete="off"
            placeholder="123456"
            className="text-center font-mono text-lg tracking-widest"
            value={code}
            onChange={(event) => {
              setCode(digitsOf(event.target.value));
              setDevice(null);
            }}
          />
        </Field>
        <Button type="submit" disabled={code.length < CODE_LENGTH} loading={busy !== null}>
          {t("Find the device")}
        </Button>
      </form>
      {device && (
        <Approve
          code={code}
          device={device}
          onDone={() => {
            setCode("");
            setDevice(null);
          }}
        />
      )}
    </Section>
  );
};
