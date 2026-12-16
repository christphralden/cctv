import type { ComponentProps } from "react";
import { cn } from "@/lib/cn";

export function Input({ className, ...props }: ComponentProps<"input">) {
  return (
    <input
      className={cn(
        "w-full rounded border border-border bg-white/[0.03] px-3 py-2 text-[13px] text-foreground shadow-glass-inset placeholder:text-muted-foreground focus-visible:border-foreground focus-visible:outline-none",
        className,
      )}
      {...props}
    />
  );
}
