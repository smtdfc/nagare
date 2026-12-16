import { useRef, useState } from "react";

import { ChatInput, ChatInputSubmission } from "@/components/chat-input";
import { createFileRoute, useNavigate } from "@tanstack/react-router";
import SuggestionPrompt from "@/components/suggestion-prompt";
import { SidebarTrigger } from "@/components/ui/sidebar";
import { SessionService } from "@/services/session";
import { sessionQuery, sessionsQuery } from "@/queries/session";
import { queryClient } from "@/lib/query-client";
import { Session } from "@nagare-app/dtos";

export const Route = createFileRoute("/(dashboard)/")({
  component: Home,
});

function Home() {
  const [prompt, setPrompt] = useState("");
  const [isSubmitting, setIsSubmitting] = useState(false);
  const inputRef = useRef<HTMLTextAreaElement>(null);
  const submitting = useRef(false);
  const navigate = useNavigate();
  const handleSubmit = async (data: ChatInputSubmission) => {
    if (submitting.current) return;
    submitting.current = true;
    setIsSubmitting(true);
    try {
      const session = await SessionService.createSession({
        title: data.text,
        current_model: data.modelData.model,
        current_provider_id: data.modelData.provider,
      });

      queryClient.setQueryData(sessionQuery(session.id).queryKey, session);
      queryClient.setQueryData<Session[]>(
        sessionsQuery.queryKey,
        (current = []) =>
          current.some((item) => item.id === session.id)
            ? current
            : [...current, session],
      );
      void queryClient.invalidateQueries({ queryKey: sessionsQuery.queryKey });
      queryClient.setQueryData(["conversation", session.id], data);
      await navigate({ to: "/conversation/$id", params: { id: session.id } });
    } catch (error) {
      submitting.current = false;
      setIsSubmitting(false);
      throw error;
    }
  };

  return (
    <main className="relative flex min-h-svh items-center justify-center overflow-hidden px-6 py-16">
      <SidebarTrigger className="absolute top-3 left-3" />
      <div
        aria-hidden
        className="pointer-events-none absolute inset-0 -z-10 bg-[radial-gradient(60%_50%_at_50%_0%,var(--color-muted),transparent_70%)]"
      />

      <div className="w-full max-w-2xl text-center">
        <h1 className="mt-4 text-4xl font-semibold tracking-tight text-balance sm:text-5xl">
          How can I help you today?
        </h1>

        <p className="mx-auto mt-4 max-w-xl text-sm text-balance text-muted-foreground sm:text-base">
          Ask me to find files, summarize documents, draft messages, or take
          care of everyday tasks on your computer.
        </p>

        <div className="mt-8">
          <SuggestionPrompt
            isShow={prompt.trim() === ""}
            onSelect={(text) => {
              setPrompt(text);
              inputRef.current?.focus();
            }}
          />
          <ChatInput
            ref={inputRef}
            value={prompt}
            onSubmit={handleSubmit}
            onValueChange={setPrompt}
            disabled={isSubmitting}
            modelData={{ model: "", provider: "" }}
          />
        </div>
      </div>
    </main>
  );
}
