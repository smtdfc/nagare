import {
  CalendarIcon,
  FileTextIcon,
  FolderOpenIcon,
  MailIcon,
} from "lucide-react";
import { Button } from "./ui/button";

const suggestions = [
  {
    label: "Summarize a document",
    prompt: "Summarize this document and pull out the key points.",
    icon: FileTextIcon,
  },
  {
    label: "Organize my files",
    prompt: "Help me organize the files in my Downloads folder.",
    icon: FolderOpenIcon,
  },
  {
    label: "Draft an email",
    prompt: "Draft a polite email to reschedule tomorrow's meeting.",
    icon: MailIcon,
  },
  {
    label: "Plan my day",
    prompt: "Help me plan my day around my tasks and meetings.",
    icon: CalendarIcon,
  },
];

type SuggestionPromptProps = {
  isShow: boolean;
  onSelect: (text: string) => void;
};

export default function SuggestionPrompt({
  isShow,
  onSelect,
}: SuggestionPromptProps) {
  return (
    <>
      {isShow && (
        <div className="mb-4 flex flex-wrap justify-center gap-2">
          {suggestions.map(({ label, prompt: text, icon: Icon }) => (
            <Button
              key={label}
              type="button"
              variant="outline"
              size="sm"
              className="rounded-full text-muted-foreground hover:text-foreground"
              onClick={() => {
                onSelect(text);
              }}
            >
              <Icon className="size-3.5" />
              {label}
            </Button>
          ))}
        </div>
      )}
    </>
  );
}
