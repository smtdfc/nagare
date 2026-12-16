"use client"

import * as React from "react"

import { cn } from "@/lib/utils"

function CodeBlock({ className, ...props }: React.ComponentProps<"div">) {
  return (
    <div
      data-slot="code-block"
      className={cn("overflow-hidden rounded-lg border bg-muted/40", className)}
      {...props}
    />
  )
}

function CodeBlockContent({
  wrap = false,
  className,
  ...props
}: React.ComponentProps<"pre"> & { wrap?: boolean }) {
  return (
    <pre
      data-slot="code-block-content"
      className={cn(
        "overflow-auto p-3 text-xs leading-relaxed",
        wrap && "whitespace-pre-wrap break-words",
        className,
      )}
      {...props}
    />
  )
}

export { CodeBlock, CodeBlockContent }
