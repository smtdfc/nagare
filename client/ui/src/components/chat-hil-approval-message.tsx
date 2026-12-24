"use client";

import { useState } from "react";

import { getErrorMessage } from "@/lib/error";
import { SessionService } from "@/services/session";
import { Button } from "./ui/button";
import { toast } from "./ui/toast";

type ChatHILApprovalMessageProps = {
  sessionID: string;
  requestID: string;
  prompt: string;
  initialDecision?: boolean | null;
  onDecision?: (approved: boolean) => void;
};

export function ChatHILApprovalMessage({
  sessionID,
  requestID,
  prompt,
  initialDecision,
  onDecision,
}: ChatHILApprovalMessageProps) {
  const [busy, setBusy] = useState(false);
  const [decision, setDecision] = useState<boolean | null>(initialDecision ?? null);

  const respond = async (approved: boolean) => {
    if (busy || decision !== null) return;

    setBusy(true);
    try {
      await SessionService.approveHIL(sessionID, requestID, approved);
      setDecision(approved);
      onDecision?.(approved);
    } catch (error) {
      toast.add({
        type: "error",
        description: getErrorMessage(error),
        priority: "high",
      });
    } finally {
      setBusy(false);
    }
  };

  return (
    <div className="flex w-full flex-col gap-3 rounded-lg border bg-muted/40 p-3">
      <p className="text-sm leading-relaxed">{prompt}</p>
      <div className="flex gap-2">
        <Button
          type="button"
          size="sm"
          disabled={busy || decision !== null}
          onClick={() => void respond(true)}
        >
          Approve
        </Button>
        <Button
          type="button"
          size="sm"
          variant="outline"
          disabled={busy || decision !== null}
          onClick={() => void respond(false)}
        >
          Deny
        </Button>
      </div>
      {decision !== null && (
        <p className="text-xs text-muted-foreground">
          {decision ? "Approved" : "Denied"}
        </p>
      )}
    </div>
  );
}
