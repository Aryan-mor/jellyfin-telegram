import { Trash2 } from "lucide-react";
import { toast } from "sonner";
import { confirm } from "@/components/confirm";
import { ErrorNote, Section } from "@/components/page";
import { Button } from "@/components/ui/button";
import { Switch } from "@/components/ui/switch";
import {
  Table,
  TableBody,
  TableCell,
  TableHead,
  TableHeader,
  TableRow,
} from "@/components/ui/table";
import { messageOf, useAction } from "@/hooks/use-action";
import { ago } from "@/lib/format";
import { t } from "@/lib/i18n";
import { remove, write } from "@/lib/service";
import { ChangePassword } from "./change-password";
import { useRefreshUsers, useUsers } from "./queries";
import type { User } from "./schema";

interface RowProps {
  user: User;
  /** The service keeps at least one administrator. */
  isLastAdmin: boolean;
}

const Row = ({ user: { id, name, admin, devices, lastSeen }, isLastAdmin }: RowProps) => {
  const refresh = useRefreshUsers();
  const { busy, start } = useAction<"admin" | "delete">();
  const setAdmin = async (on: boolean) => {
    await write(`/panel/users/${id}`, { admin: on });
    await refresh();
  };
  const deleteUser = async () => {
    const agreed = await confirm({
      title: t("Delete {{name}}?", { name }),
      text: t(
        "The watched marks and favourites of this user are deleted too. This cannot be undone.",
      ),
      button: t("Delete"),
      danger: true,
    });
    if (agreed) {
      await remove(`/panel/users/${id}`);
      toast(t("User deleted"));
      await refresh();
    }
  };
  const deleteLabel = t("Delete {{name}}", { name });
  return (
    <TableRow>
      <TableCell className="font-medium">{name}</TableCell>
      <TableCell>
        <Switch
          aria-label={t("{{name}} is an administrator", { name })}
          checked={admin}
          disabled={isLastAdmin || busy !== null}
          onCheckedChange={(on) => {
            start("admin", () => setAdmin(on));
          }}
        />
      </TableCell>
      <TableCell className="tabular-nums">{devices}</TableCell>
      <TableCell>{lastSeen === "" ? "–" : ago(Date.parse(lastSeen) / 1000)}</TableCell>
      <TableCell className="text-end">
        <ChangePassword id={id} name={name} />
        <Button
          size="icon"
          variant="ghost"
          aria-label={deleteLabel}
          title={deleteLabel}
          disabled={isLastAdmin}
          loading={busy === "delete"}
          onClick={() => {
            start("delete", deleteUser);
          }}
        >
          {busy !== "delete" && <Trash2 />}
        </Button>
      </TableCell>
    </TableRow>
  );
};

/** Everyone who can sign in, with their role and devices. */
export const UserTable = () => {
  const { data, error } = useUsers();
  if (error) {
    return <ErrorNote>{messageOf(error)}</ErrorNote>;
  }
  if (!data) {
    return null;
  }
  const admins = data.items.filter(({ admin }) => admin).length;
  return (
    <Section title={t("Users")}>
      <Table>
        <TableHeader>
          <TableRow>
            <TableHead>{t("User name")}</TableHead>
            <TableHead>{t("Administrator")}</TableHead>
            <TableHead>{t("Devices")}</TableHead>
            <TableHead>{t("Last seen")}</TableHead>
            <TableHead>
              <span className="sr-only">{t("Actions")}</span>
            </TableHead>
          </TableRow>
        </TableHeader>
        <TableBody>
          {data.items.map((user) => (
            <Row key={user.id} user={user} isLastAdmin={user.admin && admins === 1} />
          ))}
        </TableBody>
      </Table>
    </Section>
  );
};
