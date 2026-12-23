import { useState } from "react";
import { toast } from "sonner";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogHeader, DialogTitle } from "@/components/ui/dialog";
import { useRefreshState } from "@/features/service/queries";
import { write } from "@/lib/service";
import { LoginForm } from "./login-form";

interface AddAccountProps {
  label: string;
  path: "/panel/accounts/login" | "/panel/share/login";
}

/** A button that signs a Telegram account in. */
export const AddAccount = ({ label, path }: AddAccountProps) => {
  const refresh = useRefreshState();
  const [open, setOpen] = useState(false);
  return (
    <>
      <Button
        size="sm"
        onClick={() => {
          setOpen(true);
        }}
      >
        {label}
      </Button>
      <Dialog
        open={open}
        onOpenChange={(isOpen) => {
          setOpen(isOpen);
          if (!isOpen) {
            // The service also drops a login nobody finishes.
            write(path, { cancel: true }).catch(() => undefined);
          }
        }}
      >
        <DialogContent aria-describedby={undefined}>
          <DialogHeader>
            <DialogTitle>{label}</DialogTitle>
          </DialogHeader>
          <LoginForm
            path={path}
            onDone={(warning) => {
              setOpen(false);
              if (warning !== "") {
                toast.error(warning);
              }
              void refresh();
            }}
          />
        </DialogContent>
      </Dialog>
    </>
  );
};
