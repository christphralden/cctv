import type { ReactNode } from "react";
import { SoftLink } from "@/ui/atoms/soft-link";
import { MonoLabel } from "@/ui/atoms/mono-label";
import { NameChip, StatusChip } from "@/ui/tile-chip";
import { SignalPlaceholder } from "@/ui/signal-placeholder";
import type { Status } from "../status";

type Props = {
  name: string;
  camId: string;
  status: Status;
  timecode: string;
  href: string;
  error?: string;
  onOpen: () => void;
  /** The live video host; rendered above the placeholder. */
  video: ReactNode;
};

export function CameraTile({
  name,
  camId,
  status,
  timecode,
  href,
  error,
  onOpen,
  video,
}: Props) {
  return (
    <SoftLink
      href={href}
      onNavigate={onOpen}
      aria-label={name}
      className="group relative block aspect-video overflow-hidden rounded border border-border bg-surface shadow-glass-inset transition-colors hover:border-white/[0.16]"
    >
      <div className="absolute inset-0 bg-viewer" />
      {status !== "online" && (
        <SignalPlaceholder detail={status === "offline" ? error : undefined} />
      )}
      <div className="absolute inset-0">{video}</div>
      <span className="absolute left-3 top-3">
        <NameChip>{name}</NameChip>
      </span>
      <span className="absolute right-3 top-3">
        <StatusChip status={status} />
      </span>
      <MonoLabel className="absolute bottom-3 left-3 text-sm text-white">
        {camId} · {timecode}
      </MonoLabel>
    </SoftLink>
  );
}
