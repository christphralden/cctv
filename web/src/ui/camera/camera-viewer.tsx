import type { ReactNode } from "react";
import { SignalPlaceholder } from "@/ui/signal-placeholder";
import type { Status } from "@/ui/status";
import { MonoLabel } from "@/ui/atoms/mono-label";

type Props = {
  status: Status;
  timecode: string;
  error?: string;
  video: ReactNode;
  panel?: ReactNode;
};

export function CameraViewer({ status, timecode, error, video, panel }: Props) {
  return (
    <section className="relative mx-auto aspect-video w-[min(100%,calc((100vh-9rem)*16/9))] overflow-hidden rounded border border-border bg-viewer shadow-glass-inset">
      {status !== "online" && (
        <SignalPlaceholder detail={status === "offline" ? error : undefined} />
      )}
      <div className="absolute inset-0">{video}</div>
      {panel && panel}
      <MonoLabel className="absolute bottom-4 left-4 text-white/60">
        {timecode}
      </MonoLabel>
    </section>
  );
}
