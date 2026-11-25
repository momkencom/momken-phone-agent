"use client";

import { useState } from "react";
import { AlertTriangle } from "lucide-react";
import { Button } from "@/components/ui/button";
import { Dialog, DialogContent, DialogDescription, DialogFooter, DialogHeader, DialogTitle } from "@/components/ui/dialog";

export function ToolAction({
  title,
  requiresConfirmation,
  onExecute,
  disabled = false,
  label = "Run tool",
}: {
  title: string;
  requiresConfirmation: boolean;
  onExecute: () => void;
  disabled?: boolean;
  label?: string;
}) {
  const [open, setOpen] = useState(false);
  const run = () => {
    if (requiresConfirmation) setOpen(true);
    else onExecute();
  };

  return (
    <>
      <Button type="button" onClick={run} disabled={disabled}>{label}</Button>
      <Dialog open={open} onOpenChange={setOpen}>
        <DialogContent>
          <DialogHeader>
            <div className="mb-1 flex size-10 items-center justify-center rounded-xl bg-amber-500/10 text-amber-600"><AlertTriangle className="size-5" /></div>
            <DialogTitle>Confirm sensitive action</DialogTitle>
            <DialogDescription>
              You are about to run <strong>{title}</strong> on your connected Android phone. The phone&apos;s selected control mode governs whether this action is permitted. Android may still show system permission dialogs.
            </DialogDescription>
          </DialogHeader>
          <DialogFooter>
            <Button type="button" variant="outline" onClick={() => setOpen(false)}>Cancel</Button>
            <Button type="button" onClick={() => { setOpen(false); onExecute(); }}>Confirm and run</Button>
          </DialogFooter>
        </DialogContent>
      </Dialog>
    </>
  );
}
