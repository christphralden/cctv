import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

/** Mono micro-label: the type voice for data, ids, status and timecodes. */
export function MonoLabel({ className, ...props }: ComponentProps<"span">) {
  return (
    <span
      className={cn("font-mono text-sm tracking-[0.08em]", className)}
      {...props}
    />
  );
}
