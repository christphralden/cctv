import type { ReactNode } from "react";
import { cn } from "@/lib/cn";
import { MonoLabel } from "@/ui/atoms/mono-label";
import { statusLabel, statusText, type Status } from "@/ui/status";

const chip =
  "rounded-[4px] border border-white/5 bg-black/40 px-2 py-1 backdrop-blur-md";

export function NameChip({ children }: { children: ReactNode }) {
  return (
    <MonoLabel className={cn(chip, "text-foreground")}>{children}</MonoLabel>
  );
}

export function StatusChip({ status }: { status: Status }) {
  return (
    <MonoLabel
      className={cn(chip, "flex items-center gap-2", statusText[status])}
    >
      {statusLabel[status]}
    </MonoLabel>
  );
}
