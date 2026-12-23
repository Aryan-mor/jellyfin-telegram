import {
  AlertDialog,
  AlertDialogCancel,
  AlertDialogContent,
  AlertDialogDescription,
  AlertDialogFooter,
  AlertDialogHeader,
  AlertDialogTitle,
} from "@/components/ui/alert-dialog";
import { Button } from "@/components/ui/button";
import { t } from "@/lib/i18n";
import { createStore, useStore } from "@/lib/store";

interface Question {
  title: string;
  text: string;
  button: string;
  danger?: boolean;
}
type OpenQuestion = Question & { answer: (yes: boolean) => void };

const question = createStore<OpenQuestion | null>(null);

/** Asks the person before something that cannot be undone, or that stops playback. */
export const confirm = (asked: Question) =>
  new Promise<boolean>((resolve) => {
    question.get()?.answer(false);
    question.set({
      ...asked,
      answer: (yes) => {
        question.set(null);
        resolve(yes);
      },
    });
  });

/** Draws the question. The window needs it once. */
export const ConfirmHost = () => {
  const open = useStore(question);
  return (
    <AlertDialog
      open={open !== null}
      onOpenChange={(isOpen) => {
        if (!isOpen) {
          open?.answer(false);
        }
      }}
    >
      {open && (
        <AlertDialogContent>
          <AlertDialogHeader>
            <AlertDialogTitle>{open.title}</AlertDialogTitle>
            <AlertDialogDescription>{open.text}</AlertDialogDescription>
          </AlertDialogHeader>
          <AlertDialogFooter>
            <AlertDialogCancel>{t("Cancel")}</AlertDialogCancel>
            <Button
              variant={open.danger === true ? "destructive" : "default"}
              onClick={() => {
                open.answer(true);
              }}
            >
              {open.button}
            </Button>
          </AlertDialogFooter>
        </AlertDialogContent>
      )}
    </AlertDialog>
  );
};
