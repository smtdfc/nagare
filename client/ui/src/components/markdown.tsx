"use client";

import * as React from "react";
import ReactMarkdown from "react-markdown";
import rehypeKatex from "rehype-katex";
import remarkGfm from "remark-gfm";
import remarkMath from "remark-math";
import "katex/dist/katex.min.css";

import { CodeBlock, CodeBlockContent } from "@/components/ui/code-block";

function normalizeMathDelimiters(text: string): string {
  return text
    .split(/(```[\s\S]*?```|`[^`\n]+`)/g)
    .map((part, index) => {
      if (index % 2 === 1) return part;
      return part
        .replace(/\\\[([\s\S]*?)\\\]/g, (_m, expr) => `$$${expr}$$`)
        .replace(/\\\(([\s\S]*?)\\\)/g, (_m, expr) => `$${expr}$`);
    })
    .join("");
}

export const Markdown = React.memo(function Markdown({
  children,
}: {
  children: string;
}) {
  return (
    <div className="flex min-w-0 flex-col gap-2 text-sm leading-relaxed wrap-break-word [&_.katex-display]:overflow-x-auto [&_.katex-display]:py-1">
      <ReactMarkdown
        remarkPlugins={[remarkGfm, remarkMath]}
        rehypePlugins={[rehypeKatex]}
        components={{
          h1: ({ children }) => (
            <h1 className="mt-2 text-lg font-semibold tracking-tight">
              {children}
            </h1>
          ),
          h2: ({ children }) => (
            <h2 className="mt-2 text-base font-semibold tracking-tight">
              {children}
            </h2>
          ),
          h3: ({ children }) => (
            <h3 className="mt-1 text-sm font-semibold">{children}</h3>
          ),
          p: ({ children }) => <p className="whitespace-pre-wrap">{children}</p>,
          ul: ({ children }) => (
            <ul className="list-disc space-y-1 pl-5">{children}</ul>
          ),
          ol: ({ children }) => (
            <ol className="list-decimal space-y-1 pl-5">{children}</ol>
          ),
          li: ({ children }) => <li className="leading-relaxed">{children}</li>,
          blockquote: ({ children }) => (
            <blockquote className="border-l-2 border-border pl-3 text-muted-foreground italic">
              {children}
            </blockquote>
          ),
          a: ({ href, children }) => (
            <a
              href={href}
              target="_blank"
              rel="noreferrer"
              className="text-primary underline underline-offset-4 hover:opacity-80"
            >
              {children}
            </a>
          ),
          hr: () => <hr className="my-2 border-border" />,
          table: ({ children }) => (
            <div className="overflow-x-auto rounded-lg border border-border">
              <table className="w-full border-collapse text-left text-xs">
                {children}
              </table>
            </div>
          ),
          thead: ({ children }) => (
            <thead className="bg-muted/50 font-medium">{children}</thead>
          ),
          th: ({ children }) => (
            <th className="border-b border-border px-3 py-2">{children}</th>
          ),
          td: ({ children }) => (
            <td className="border-b border-border px-3 py-2 last:border-b-0">
              {children}
            </td>
          ),
          code: ({ className, children, ...props }) => (
            <code
              className={
                className ??
                "rounded bg-muted px-1.5 py-0.5 font-mono text-xs"
              }
              {...props}
            >
              {children}
            </code>
          ),
          pre: ({ children }) => {
            const child = React.Children.only(children) as React.ReactElement<{
              className?: string;
              children?: React.ReactNode;
            }>;
            const match = /language-(\w+)/.exec(child?.props?.className ?? "");
            const language = match?.[1];
            const content = String(child?.props?.children ?? "").replace(
              /\n$/,
              "",
            );

            return (
              <CodeBlock>
                <CodeBlockContent wrap className="max-h-64">
                  {language ? (
                    <span className="mb-1 block text-[10px] uppercase text-muted-foreground">
                      {language}
                    </span>
                  ) : null}
                  {content}
                </CodeBlockContent>
              </CodeBlock>
            );
          },
        }}
      >
        {normalizeMathDelimiters(children)}
      </ReactMarkdown>
    </div>
  );
});
