import { useState } from "react";
import { CheckGroup } from "@/components/check-option";
import { Button } from "@/components/ui/button";
import { useAction } from "@/hooks/use-action";
import { handle, joined } from "@/lib/format";
import { t } from "@/lib/i18n";
import { write } from "@/lib/service";

const MOST_BOTS = 3;

interface ReuseBotsProps {
  path: "/panel/bots/reuse" | "/setup/auto/reuse";
  owned: { username: string; name: string }[];
  disabled: boolean;
  onStarted: () => Promise<unknown>;
}

/** Offers the bots an account already has, for an account that may not make more. */
export const ReuseBots = ({ path, owned, disabled, onStarted }: ReuseBotsProps) => {
  const [picked, setPicked] = useState<string[]>([]);
  const { busy, start } = useAction<"reuse">();
  const reuse = async () => {
    await write(path, { usernames: picked });
    setPicked([]);
    await onStarted();
  };
  return (
    <div className="space-y-2">
      <p className="text-sm">
        {t(
          "This account already has the most bots Telegram allows. Pick bots to reuse; their old token stops working.",
        )}
      </p>
      <CheckGroup
        options={owned.map(({ username, name }) => ({
          id: username,
          label: joined([handle(username), name]),
        }))}
        value={picked}
        onChange={setPicked}
      />
      <div className="flex justify-end">
        <Button
          size="sm"
          disabled={picked.length === 0 || picked.length > MOST_BOTS || disabled}
          loading={busy !== null}
          onClick={() => {
            start("reuse", reuse);
          }}
        >
          {t("Use the selected bots")}
        </Button>
      </div>
    </div>
  );
};
