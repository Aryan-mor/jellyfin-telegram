import { useState, type SyntheticEvent } from "react";
import { toast } from "sonner";
import { CheckOption } from "@/components/check-option";
import { Field, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { MIN_PASSWORD, NewPassword } from "./new-password";
import { useRefreshUsers } from "./queries";

/** Makes an account for another person. */
export const AddUser = () => {
  const refresh = useRefreshUsers();
  const { busy, start } = useAction<"add">();
  const [name, setName] = useState("");
  const [password, setPassword] = useState("");
  const [admin, setAdmin] = useState(false);
  const add = async () => {
    await write("/panel/users", { name: name.trim(), password, admin });
    setName("");
    setPassword("");
    setAdmin(false);
    toast(t("User added"));
    await refresh();
  };
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    start("add", add);
  };
  return (
    <Section
      title={t("Add a user")}
      text={t("Everyone gets their own Continue Watching, favourites and watched marks.")}
    >
      <form className="space-y-3" onSubmit={submit}>
        <div className="grid gap-3 sm:grid-cols-2">
          <Field label={t("User name")}>
            <Input
              autoComplete="off"
              value={name}
              onChange={(event) => {
                setName(event.target.value);
              }}
            />
          </Field>
          <NewPassword value={password} onChange={setPassword} />
        </div>
        <CheckOption
          label={t("Administrator: may manage the server and the requests of everyone")}
          checked={admin}
          onChange={setAdmin}
        />
        <Button
          type="submit"
          disabled={name.trim() === "" || password.length < MIN_PASSWORD}
          loading={busy !== null}
        >
          {t("Add user")}
        </Button>
      </form>
    </Section>
  );
};
