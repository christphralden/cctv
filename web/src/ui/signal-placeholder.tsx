import type { ReactNode } from "react";
import { MonoLabel } from "@/ui/atoms/mono-label";

/** Dither pane for connecting / offline video areas. Status is shown by the chip, so only the error detail is text. */
export function SignalPlaceholder({ detail }: { detail?: ReactNode }) {
  return (
    <>
      <div className="absolute inset-0 bg-dither" />
      <div className="absolute inset-0 flex flex-col items-center justify-center gap-2 text-muted-foreground">
        <span className="font-mono text-[9px] tracking-[0.3em] opacity-40">
          .:-=+*#*+=-:.
        </span>
        {detail && (
          <MonoLabel className="max-w-[80%] truncate text-[10px]">
            {detail}
          </MonoLabel>
        )}
      </div>
    </>
  );
}
