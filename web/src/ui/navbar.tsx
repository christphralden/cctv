import { Button } from "@/ui/atoms/button";
import { MonoLabel } from "@/ui/atoms/mono-label";
import { SoftLink } from "@/ui/atoms/soft-link";
import { cn } from "@/lib/cn";
import { containerClass } from "@/ui/templates/container";

type Props = {
  clock: string;
  camerasHref: string;
  camerasActive: boolean;
  onNavigateCameras: () => void;
  onSignOut: () => void;
};

export function Navbar({
  clock,
  camerasHref,
  camerasActive,
  onNavigateCameras,
  onSignOut,
}: Props) {
  return (
    <header className="h-12 w-full shrink-0 border-b border-border bg-background text-md font-medium">
      <div
        className={cn(
          containerClass,
          "flex h-full items-center justify-between",
        )}
      >
        <div className="flex items-center gap-6">
          <SoftLink
            href={camerasHref}
            onNavigate={onNavigateCameras}
            className={cn(
              "transition-colors",
              camerasActive
                ? "text-accent"
                : "text-muted-foreground hover:text-foreground",
            )}
          >
            Cameras
          </SoftLink>
          <SoftLink href="http://127.0.0.1:1984/" target="_blank">
            GO2RTC
          </SoftLink>
        </div>
        <div className="flex items-center gap-6">
          <MonoLabel className="text-muted-foreground">{clock}</MonoLabel>
          <Button
            variant="ghost"
            onClick={onSignOut}
            className="text-md font-medium"
          >
            Sign out
          </Button>
        </div>
      </div>
    </header>
  );
}
