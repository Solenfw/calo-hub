"use client";

import { useEffect, useRef } from "react";

type ConfirmDialogProps = {
  open: boolean;
  title: string;
  message?: string;
  confirmLabel?: string;
  busy?: boolean;
  onConfirm: () => void;
  onCancel: () => void;
};

/**
 * In-app replacement for window.confirm(). Browsers let users silence native
 * dialogs for a site ("Don't allow this page to prompt you again"), after which
 * window.confirm() returns false without asking; this dialog cannot be blocked.
 * Escape and clicking the backdrop cancel; Cancel has focus by default.
 */
export function ConfirmDialog({
  open,
  title,
  message,
  confirmLabel = "Confirm",
  busy = false,
  onConfirm,
  onCancel,
}: ConfirmDialogProps) {
  const dialogRef = useRef<HTMLDialogElement | null>(null);

  useEffect(() => {
    const dialog = dialogRef.current;
    if (!dialog) {
      return;
    }
    if (open && !dialog.open) {
      dialog.showModal();
    } else if (!open && dialog.open) {
      dialog.close();
    }
  }, [open]);

  return (
    <dialog
      ref={dialogRef}
      aria-labelledby="confirm-dialog-title"
      onCancel={(event) => {
        // Escape: keep React state in charge of closing.
        event.preventDefault();
        if (!busy) {
          onCancel();
        }
      }}
      onClick={(event) => {
        // A click on the <dialog> itself (not its content) is a backdrop click.
        if (event.target === event.currentTarget && !busy) {
          onCancel();
        }
      }}
      className="m-auto w-full max-w-sm rounded-xl bg-surface-container-lowest p-0 text-on-surface shadow-2xl backdrop:bg-black/40"
    >
      <div className="p-6">
        <h2 id="confirm-dialog-title" className="text-lg font-bold">
          {title}
        </h2>
        {message ? <p className="mt-2 text-sm text-on-surface-variant">{message}</p> : null}

        <div className="mt-6 flex justify-end gap-3">
          <button
            type="button"
            autoFocus
            onClick={onCancel}
            disabled={busy}
            className="cursor-pointer rounded-lg border border-outline-variant px-4 py-2 text-sm font-bold disabled:opacity-60"
          >
            Cancel
          </button>
          <button
            type="button"
            onClick={onConfirm}
            disabled={busy}
            className="cursor-pointer rounded-lg bg-error px-4 py-2 text-sm font-bold text-on-error disabled:opacity-60"
          >
            {busy ? "Working..." : confirmLabel}
          </button>
        </div>
      </div>
    </dialog>
  );
}
