import { RotateCw } from "lucide-react";
import { useCameras } from "@/features/cameras/hooks/use-cameras";
import { Button } from "@/ui/atoms/button";
import { cn } from "@/lib/cn";

export function RefreshButton() {
  const { refetch, fetchStatus } = useCameras();
  const fetching = fetchStatus === "fetching";
  return (
    <Button
      variant="ghost"
      className="group"
      aria-label="Refresh cameras"
      disabled={fetching}
      onClick={() => refetch()}
    >
      <RotateCw
        className={cn(
          "size-4",
          fetching && "animate-spin",
          "group-hover:rotate-20",
          "transition-transform duration-150 ease-in-out",
        )}
      />
    </Button>
  );
}
