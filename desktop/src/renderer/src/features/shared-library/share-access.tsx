import { useState } from "react";
import { toast } from "sonner";
import { z } from "zod";
import { CopyField } from "@/components/copy-field";
import { EmptyNote, Field, Row, Section } from "@/components/page";
import { StatusBadge } from "@/components/status-badge";
import { Button } from "@/components/ui/button";
import { Input } from "@/components/ui/input";
import { useAction } from "@/hooks/use-action";
import { handle } from "@/lib/format";
import { t } from "@/lib/i18n";
import { ask, write } from "@/lib/service";
import { flag, list, text } from "@/lib/service-schema";

const invitationSchema = z.object({ link: z.string(), channel: z.string() });
const memberSchema = z.object({
  userId: z.number(),
  name: text,
  username: text,
  partner: flag,
});
const membersSchema = z.object({ members: list(memberSchema) });

type Invitation = z.infer<typeof invitationSchema>;
type Member = z.infer<typeof memberSchema>;

const Invite = () => {
  const [invitation, setInvitation] = useState<Invitation | null>(null);
  const { busy, start } = useAction<"invite">();
  return (
    <>
      <Row
        title={t("1. Invite them to the channel")}
        text={t("The link works for one person, for 7 days.")}
      >
        <Button
          size="sm"
          variant="outline"
          loading={busy !== null}
          onClick={() => {
            start("invite", async () => {
              setInvitation(await ask("/panel/share/invite", {}, invitationSchema));
            });
          }}
        >
          {t("Make an invite link")}
        </Button>
      </Row>
      {invitation && (
        <>
          <CopyField label={t("Invite link")} value={invitation.link} />
          <CopyField
            label={t("What they paste as their channel in the setup of Kino")}
            value={invitation.channel}
          />
        </>
      )}
    </>
  );
};

const MemberRow = ({ member, onChanged }: { member: Member; onChanged: () => Promise<void> }) => {
  const { busy, start } = useAction<"admit">();
  const { userId, name, username, partner } = member;
  return (
    <Row title={name} text={username === "" ? undefined : handle(username)}>
      {partner ? (
        <StatusBadge tone="ok">{t("has access")}</StatusBadge>
      ) : (
        <Button
          size="sm"
          loading={busy !== null}
          onClick={() => {
            start("admit", async () => {
              await write("/panel/share/admit", { userId });
              await onChanged();
            });
          }}
        >
          {t("Give access")}
        </Button>
      )}
    </Row>
  );
};

const Members = () => {
  const [members, setMembers] = useState<Member[] | null>(null);
  const { busy, start } = useAction<"members">();
  const load = async () => {
    setMembers((await ask("/panel/share/members", {}, membersSchema)).members);
  };
  return (
    <>
      <Row
        title={t("2. Give them access")}
        text={t("They can then add, change and delete files in the channel, and add bots to it.")}
      >
        <Button
          size="sm"
          variant="outline"
          loading={busy !== null}
          onClick={() => {
            start("members", load);
          }}
        >
          {t("Show who joined")}
        </Button>
      </Row>
      {members?.map((member) => (
        <MemberRow key={member.userId} member={member} onChanged={load} />
      ))}
      {members?.length === 0 && <EmptyNote>{t("Nobody has joined yet.")}</EmptyNote>}
    </>
  );
};

const TheirBots = () => {
  const [usernames, setUsernames] = useState("");
  const { busy, start } = useAction<"bots">();
  const add = async () => {
    await write("/panel/share/bots", { usernames });
    setUsernames("");
    toast(t("The bots are admins now."));
  };
  return (
    <form
      className="space-y-3"
      onSubmit={(event) => {
        event.preventDefault();
        start("bots", add);
      }}
    >
      <Field
        label={t("3. Add the bots their setup made")}
        hint={t(
          "Only when their setup asks for it. Telegram does not let a new admin add bots yet.",
        )}
      >
        <Input
          dir="ltr"
          value={usernames}
          placeholder="@first_bot @second_bot"
          onChange={(event) => {
            setUsernames(event.target.value);
          }}
        />
      </Field>
      <div className="flex justify-end">
        <Button
          type="submit"
          size="sm"
          variant="outline"
          disabled={usernames.trim() === ""}
          loading={busy !== null}
        >
          {t("Make admins")}
        </Button>
      </div>
    </form>
  );
};

/** Lets someone else run a Kino of their own on this channel. */
export const ShareAccess = () => (
  <Section
    title={t("Share the library with someone else")}
    text={t(
      "They run Kino on their own computer, with their own Telegram account and bots, on this same channel. To let someone only watch, add them under Users instead.",
    )}
  >
    <Invite />
    <Members />
    <TheirBots />
  </Section>
);
