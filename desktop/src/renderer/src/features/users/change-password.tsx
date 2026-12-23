import { KeyRound } from "lucide-react";
import { useState, type ReactElement, type SyntheticEvent } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import {
  Dialog,
  DialogContent,
  DialogDescription,
  DialogFooter,
  DialogHeader,
  DialogTitle,
  DialogTrigger,
} from "@/components/ui/dialog";
import { useAction } from "@/hooks/use-action";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";
import { MIN_PASSWORD, NewPassword } from "./new-password";
import { useRefreshUsers } from "./queries";
import type { User } from "./schema";

interface ChangePasswordProps extends Pick<User, "id" | "name"> {
  /** The button that opens the dialog, a small key when left out. */
  trigger?: ReactElement;
}

/** Sets a new password for one user. */
export const ChangePassword = ({ id, name, trigger }: ChangePasswordProps) => {
  const refresh = useRefreshUsers();
  const { busy, start } = useAction<"save">();
  const [open, setOpen] = useState(false);
  const [password, setPassword] = useState("");
  const show = (isOpen: boolean) => {
    setOpen(isOpen);
    setPassword("");
  };
  const save = async () => {
    await write(`/panel/users/${id}`, { password });
    show(false);
    toast(t("Password changed"));
    await refresh();
  };
  const submit = (event: SyntheticEvent) => {
    event.preventDefault();
    start("save", save);
  };
  const title = t("New password for {{name}}", { name });
  return (
    <Dialog open={open} onOpenChange={show}>
      <DialogTrigger asChild>
        {trigger ?? (
          <Button size="icon" variant="ghost" aria-label={title} title={title}>
            <KeyRound />
          </Button>
        )}
      </DialogTrigger>
      <DialogContent>
        <form className="space-y-4" onSubmit={submit}>
          <DialogHeader>
            <DialogTitle>{title}</DialogTitle>
            <DialogDescription>
              {t("Every device of this user is signed out and needs the new password.")}
            </DialogDescription>
          </DialogHeader>
          <NewPassword value={password} onChange={setPassword} />
          <DialogFooter>
            <Button type="submit" disabled={password.length < MIN_PASSWORD} loading={busy !== null}>
              {t("Change password")}
            </Button>
          </DialogFooter>
        </form>
      </DialogContent>
    </Dialog>
  );
};
