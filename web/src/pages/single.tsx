import { useParams } from "react-router";
import { CameraVideo } from "@/features/cameras/camera-video";
import { camId } from "@/features/cameras/format";
import {
  cameraPath,
  useCameraNav,
} from "@/features/cameras/hooks/use-camera-nav";
import { useCamera } from "@/features/cameras/hooks/use-cameras";
import { useClock } from "@/features/cameras/hooks/use-clock";
import { RefreshButton } from "@/features/cameras/refresh-button";
import { statusLabel, statusText } from "@/ui/status";
import { Toolbar } from "@/ui/toolbar";
import { CameraSelect } from "@/ui/camera/camera-select";
import { CameraViewer } from "@/ui/camera/camera-viewer";
import { cn } from "@/lib/cn";

export default function Single() {
  const { id } = useParams();
  const { cameras, index, camera, unknown } = useCamera(id);
  const select = useCameraNav(cameras, index);
  const clock = useClock();

  if (unknown)
    return <p className="text-[13px] text-destructive">Unknown camera</p>;
  if (!camera) return null;

  const items = cameras.map((c) => ({
    id: c.id,
    label: c.name,
    href: cameraPath(c.id),
    active: c.id === camera.id,
  }));
  return (
    <CameraVideo key={camera.id} camera={camera}>
      {({ video, state }) => (
        <>
          <Toolbar
            left={
              <>
                <CameraSelect items={items} onSelect={select} />
                <span className="text-muted-foreground">{camId(index)}</span>
              </>
            }
            right={
              <>
                <span className={cn(statusText[state])}>
                  {statusLabel[state]}
                </span>
                <RefreshButton />
              </>
            }
          />
          <CameraViewer
            status={state}
            timecode={state === "online" ? clock : "--:--:--"}
            error={camera.lastError}
            video={video}
          />
        </>
      )}
    </CameraVideo>
  );
}
