import type { ReactNode } from "react";
import { MonoLabel } from "@/ui/atoms/mono-label";

export function Toolbar({
  left,
  right,
}: {
  left?: ReactNode;
  right?: ReactNode;
}) {
  return (
    <div className="min-h-8 mb-4 flex items-center justify-between gap-4 h-fit">
      {left && (
        <MonoLabel className="flex items-center gap-3 text-foreground">
          {left}
        </MonoLabel>
      )}
      {right && (
        <MonoLabel className="ml-auto flex items-center gap-4 text-muted-foreground">
          {right}
        </MonoLabel>
      )}
    </div>
  );
}
